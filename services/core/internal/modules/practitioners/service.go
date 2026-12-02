package practitioners

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
	"github.com/mindwell-lk/mindwell/services/core/internal/modules/consent"
	"github.com/mindwell-lk/mindwell/services/core/internal/modules/identity"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/audit"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/authz"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/clamav"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/crypto"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/storage"
)

const piiRecordClass = "pii"

var (
	ErrForbidden         = errors.New("forbidden for active role")
	ErrAgreementRequired = errors.New("practitioner_agreement must be signed before activation")
	ErrBackgroundCheck   = errors.New("background check must be clear before approval")
	ErrInvalidInput      = errors.New("invalid input")
)

// Service implements practitioner onboarding, credential verification, and public directory search.
type Service struct {
	store   Store
	idStore identity.Store
	consent consent.Store
	cipher  *crypto.EnvelopeCipher
	scanner clamav.Scanner
	storage storage.ObjectStore
	audit   *audit.Writer
}

// NewService constructs a practitioners Service.
func NewService(
	store Store,
	idStore identity.Store,
	consentStore consent.Store,
	cipher *crypto.EnvelopeCipher,
	scanner clamav.Scanner,
	objStore storage.ObjectStore,
	auditWriter *audit.Writer,
) *Service {
	return &Service{
		store:   store,
		idStore: idStore,
		consent: consentStore,
		cipher:  cipher,
		scanner: scanner,
		storage: objStore,
		audit:   auditWriter,
	}
}

// Apply submits or updates a practitioner application into pending_review status.
func (s *Service) Apply(ctx context.Context, actor authz.Actor, in Profile, ipHash string) (Profile, error) {
	if strings.TrimSpace(in.DisplayName) == "" {
		return Profile{}, fmt.Errorf("%w: display_name is required", ErrInvalidInput)
	}
	if in.Capacity <= 0 {
		in.Capacity = 20
	}
	in.UserID = actor.UserID
	in.Status = "pending_review"
	prof, err := s.store.UpsertProfile(ctx, in)
	if err != nil {
		return Profile{}, err
	}
	s.recordAudit(ctx, actor, "practitioner.apply", "practitioner", actor.UserID.String(), in.Category, ipHash)
	return prof, nil
}

// UploadCredential AV-scans, encrypts, and stores a credential document (MW-PRAC-02).
func (s *Service) UploadCredential(ctx context.Context, actor authz.Actor, credType, issuer, number, filename, contentB64, ipHash string) (Credential, error) {
	raw, err := base64.StdEncoding.DecodeString(contentB64)
	if err != nil {
		return Credential{}, fmt.Errorf("%w: invalid base64 content", ErrInvalidInput)
	}
	if s.scanner != nil {
		if err := s.scanner.Scan(ctx, raw); err != nil {
			return Credential{}, err
		}
	}
	numEnc, err := s.cipher.Encrypt(ctx, piiRecordClass, []byte(number))
	if err != nil {
		return Credential{}, err
	}
	ext := filepath.Ext(filepath.Base(filename))
	key := fmt.Sprintf("credentials/%s/%s%s", actor.UserID.String(), uuid.NewString(), ext)
	if s.storage != nil {
		if err := s.storage.PutEncrypted(ctx, key, raw); err != nil {
			return Credential{}, err
		}
	}
	cred, err := s.store.AddCredential(ctx, Credential{
		PractitionerID: actor.UserID,
		Type:           credType,
		Issuer:         issuer,
		NumberEnc:      numEnc,
		FileKey:        key,
	})
	if err != nil {
		return Credential{}, err
	}
	s.recordAudit(ctx, actor, "practitioner.credential_upload", "credential", cred.ID.String(), credType, ipHash)
	return cred, nil
}

// ListForVerification returns applications in the verification queue for verification_officer / super_admin.
func (s *Service) ListForVerification(ctx context.Context, actor authz.Actor, status string) ([]Profile, error) {
	if !canVerify(actor) {
		return nil, ErrForbidden
	}
	return s.store.ListByStatus(ctx, status)
}

// Approve activates a practitioner after verifying checklist + signed practitioner_agreement (MW-PRAC-03, MW-PRAC-04).
// TODO(MW-Q-01): Enforce category-specific Sri Lankan registration/licence rules once confirmed with legal & clinical advisors.
func (s *Service) Approve(ctx context.Context, actor authz.Actor, practitionerID uuid.UUID, tier string, score int32, bgClear bool, notes, ipHash string) (Profile, error) {
	if !canVerify(actor) {
		return Profile{}, ErrForbidden
	}
	if !bgClear {
		return Profile{}, ErrBackgroundCheck
	}
	if err := s.requireSignedAgreement(ctx, practitionerID); err != nil {
		return Profile{}, err
	}
	prof, err := s.store.Approve(ctx, practitionerID, tier)
	if err != nil {
		return Profile{}, err
	}
	_ = s.store.AddReview(ctx, practitionerID, actor.UserID, "initial", score, notes)
	if s.idStore != nil {
		_ = s.idStore.AddUserRole(ctx, practitionerID, authz.RolePractitioner, uuid.Nil)
	}
	s.recordAudit(ctx, actor, "practitioner.approve", "practitioner", practitionerID.String(), tier, ipHash)
	return prof, nil
}

// Reject marks a practitioner application rejected with an audited reason.
func (s *Service) Reject(ctx context.Context, actor authz.Actor, practitionerID uuid.UUID, reason, ipHash string) (Profile, error) {
	if !canVerify(actor) {
		return Profile{}, ErrForbidden
	}
	if strings.TrimSpace(reason) == "" {
		return Profile{}, fmt.Errorf("%w: reason is required", ErrInvalidInput)
	}
	prof, err := s.store.Reject(ctx, practitionerID, reason)
	if err != nil {
		return Profile{}, err
	}
	s.recordAudit(ctx, actor, "practitioner.reject", "practitioner", practitionerID.String(), reason, ipHash)
	return prof, nil
}

// SearchDirectory returns only active, verified practitioners matching the public filters (MW-PRAC-05).
func (s *Service) SearchDirectory(ctx context.Context, filter DirectoryFilter) ([]Profile, error) {
	return s.store.SearchActive(ctx, filter)
}

// GetPublicProfile returns an active practitioner's public profile.
func (s *Service) GetPublicProfile(ctx context.Context, id uuid.UUID) (Profile, error) {
	p, err := s.store.GetProfile(ctx, id)
	if err != nil {
		return Profile{}, err
	}
	if p.Status != "active" {
		return Profile{}, ErrNotFound
	}
	return p, nil
}

func (s *Service) requireSignedAgreement(ctx context.Context, practitionerID uuid.UUID) error {
	if s.consent == nil {
		return ErrAgreementRequired
	}
	latest, err := s.consent.ListLatestDocuments(ctx, "practitioner_agreement", "")
	if err != nil || len(latest) == 0 {
		return ErrAgreementRequired
	}
	accepted, err := s.consent.ListActiveUserConsents(ctx, practitionerID)
	if err != nil {
		return ErrAgreementRequired
	}
	latestByID := make(map[uuid.UUID]bool, len(latest))
	for _, d := range latest {
		latestByID[d.ID] = true
	}
	for _, a := range accepted {
		if a.Kind == "practitioner_agreement" && latestByID[a.DocumentID] {
			return nil
		}
	}
	return ErrAgreementRequired
}

func (s *Service) recordAudit(ctx context.Context, actor authz.Actor, action, entity, entityID, reason, ipHash string) {
	if s.audit == nil {
		return
	}
	_, _ = s.audit.Record(ctx, audit.Input{
		ActorID:   actor.UserID,
		ActorRole: string(actor.ActiveRole),
		Action:    action,
		Entity:    entity,
		EntityID:  entityID,
		Reason:    reason,
		IPHash:    ipHash,
	})
}

func canVerify(actor authz.Actor) bool {
	if !actor.HasStaffMFA() {
		return false
	}
	return actor.ActiveRole == authz.RoleVerificationOfficer || actor.ActiveRole == authz.RoleSuperAdmin
}
