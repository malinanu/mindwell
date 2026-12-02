package payouts

import (
	"bytes"
	"context"
	"encoding/csv"
	"errors"
	"strconv"
	"sync"

	"github.com/google/uuid"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/audit"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/authz"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/crypto"
)

const bankRecordClass = "pii"

var ErrForbidden = errors.New("forbidden")

// SessionInput represents a completed or no-show billable session for payout calculation.
type SessionInput struct {
	AppointmentID  uuid.UUID
	PractitionerID uuid.UUID
	Tier           string
	GrossCents     int64
}

// PayoutItem represents one practitioner's calculated earnings for a session (MW-PAYO-01).
// TODO(MW-Q-05): Confirm final payout share per tier and withholding tax rules.
type PayoutItem struct {
	AppointmentID  uuid.UUID
	PractitionerID uuid.UUID
	GrossCents     int64
	SharePct       int
	NetCents       int64
}

// Service calculates monthly payouts, encrypts bank details, and exports bulk-transfer CSVs.
type Service struct {
	mu          sync.Mutex
	bankDetails map[uuid.UUID][]byte
	cipher      *crypto.EnvelopeCipher
	audit       *audit.Writer
}

// NewService constructs a payouts Service.
func NewService(cipher *crypto.EnvelopeCipher, auditWriter *audit.Writer) *Service {
	return &Service{
		bankDetails: make(map[uuid.UUID][]byte),
		cipher:      cipher,
		audit:       auditWriter,
	}
}

// SaveBankDetails encrypts a practitioner's bank account details (MW-PAYO-02).
func (s *Service) SaveBankDetails(ctx context.Context, actor authz.Actor, details string) error {
	enc, err := s.cipher.Encrypt(ctx, bankRecordClass, []byte(details))
	if err != nil {
		return err
	}
	s.mu.Lock()
	s.bankDetails[actor.UserID] = enc
	s.mu.Unlock()
	return nil
}

// ViewBankDetails decrypts bank details for finance_admin / super_admin only (audited).
func (s *Service) ViewBankDetails(ctx context.Context, actor authz.Actor, pracID uuid.UUID) (string, error) {
	if !actor.HasStaffMFA() || (actor.ActiveRole != authz.RoleFinanceAdmin && actor.ActiveRole != authz.RoleSuperAdmin) {
		return "", ErrForbidden
	}
	s.mu.Lock()
	enc := s.bankDetails[pracID]
	s.mu.Unlock()
	if s.audit != nil {
		_, _ = s.audit.Record(ctx, audit.Input{
			ActorID: actor.UserID, ActorRole: string(actor.ActiveRole), Action: "payouts.view_bank",
			Entity: "practitioner", EntityID: pracID.String(),
		})
	}
	if len(enc) == 0 {
		return "", nil
	}
	plain, err := s.cipher.Decrypt(ctx, bankRecordClass, enc)
	return string(plain), err
}

// CalculatePeriod computes net payouts by tier (60-70% share).
func (s *Service) CalculatePeriod(sessions []SessionInput) []PayoutItem {
	out := make([]PayoutItem, 0, len(sessions))
	for _, sess := range sessions {
		pct := sharePctForTier(sess.Tier)
		net := (sess.GrossCents * int64(pct)) / 100
		out = append(out, PayoutItem{
			AppointmentID:  sess.AppointmentID,
			PractitionerID: sess.PractitionerID,
			GrossCents:     sess.GrossCents,
			SharePct:       pct,
			NetCents:       net,
		})
	}
	return out
}

// ExportCSV generates a bulk bank-transfer CSV for finance_admin.
func (s *Service) ExportCSV(items []PayoutItem) string {
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	_ = w.Write([]string{"practitioner_id", "appointment_id", "gross_cents_lkr", "share_pct", "net_cents_lkr"})
	for _, it := range items {
		_ = w.Write([]string{
			it.PractitionerID.String(),
			it.AppointmentID.String(),
			strconv.FormatInt(it.GrossCents, 10),
			strconv.Itoa(it.SharePct),
			strconv.FormatInt(it.NetCents, 10),
		})
	}
	w.Flush()
	return buf.String()
}

func sharePctForTier(tier string) int {
	switch tier {
	case "consultant":
		return 70
	case "senior":
		return 65
	default:
		return 60
	}
}
