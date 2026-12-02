package orgs

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/mindwell-lk/mindwell/services/core/internal/modules/entitlements"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/authz"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/crypto"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/httpx"
)

const minCohortForReporting = 10

var (
	ErrForbidden      = errors.New("forbidden")
	ErrNotFound       = errors.New("organisation or programme not found")
	ErrBudgetExceeded = errors.New("programme budget cap exceeded")
	ErrInvalidCode    = errors.New("invalid or exhausted access code")
)

// Organization represents a corporate, NGO, or insurer partner.
type Organization struct {
	ID   uuid.UUID
	Kind string // "corporate", "ngo", "insurer"
	Name string
}

// Program defines a sponsored/employer/insurance credit programme.
type Program struct {
	ID               uuid.UUID
	OrgID            uuid.UUID
	CreditsPerMember int
	TierCap          string
	EligibilityMode  string // "email_domain", "code", "list", "member_id"
	BudgetCapCents   int64
	SpentCents       int64
}

// AccessCode is a single or multi-use enrolment code.
type AccessCode struct {
	Code      string
	ProgramID uuid.UUID
	MaxUses   int
	UsedCount int
}

// UtilisationReport holds aggregate-only metrics, suppressed when enrolled < 10 (MW-ORG-04).
type UtilisationReport struct {
	OrgID            uuid.UUID
	CohortSuppressed bool
	EnrolledCount    *int
	SessionsUsed     *int
}

// InsuranceClaimRow contains only insurer-agreed non-clinical fields (MW-ORG-07).
// TODO(MW-Q-13): Confirm final insurer claim field list before signing first insurer contract.
type InsuranceClaimRow struct {
	SessionDate string
	Tier        string
	AmountCents int64
}

// Service manages B2B corporate, NGO, and insurance programmes.
type Service struct {
	store   Store
	credits *entitlements.Service
	bidxKey []byte
}

// NewService constructs an orgs Service. Optional store defaults to NewMemoryStore().
func NewService(credits *entitlements.Service, blindIndexKey []byte, stores ...Store) *Service {
	var st Store
	if len(stores) > 0 && stores[0] != nil {
		st = stores[0]
	} else {
		st = NewMemoryStore()
	}
	return &Service{
		store:   st,
		credits: credits,
		bidxKey: blindIndexKey,
	}
}

// CreateOrganization registers an organization.
func (s *Service) CreateOrganization(kind, name string) Organization {
	o, _ := s.store.CreateOrganization(context.Background(), kind, name, "")
	return o
}

// CreateProgram creates a programme under orgID.
func (s *Service) CreateProgram(ctx context.Context, actor authz.Actor, orgID uuid.UUID, creditsPerMember int, tierCap, eligMode string, budgetCapCents int64) (Program, error) {
	if !actor.HasStaffMFA() || (actor.ActiveRole != authz.RoleOpsAdmin && actor.ActiveRole != authz.RoleFinanceAdmin && actor.ActiveRole != authz.RoleSuperAdmin) {
		return Program{}, ErrForbidden
	}
	return s.store.CreateProgram(ctx, orgID, creditsPerMember, tierCap, eligMode, budgetCapCents)
}

// GenerateCodes creates count access codes for a programme.
func (s *Service) GenerateCodes(ctx context.Context, actor authz.Actor, programID uuid.UUID, count, maxUses int) ([]string, error) {
	if !actor.HasStaffMFA() || (actor.ActiveRole != authz.RoleOrgAdmin && actor.ActiveRole != authz.RoleOpsAdmin && actor.ActiveRole != authz.RoleSuperAdmin) {
		return nil, ErrForbidden
	}
	if _, err := s.store.GetProgram(ctx, programID); err != nil {
		return nil, err
	}
	out := make([]string, 0, count)
	for i := 0; i < count; i++ {
		b := make([]byte, 4)
		_, _ = rand.Read(b)
		code := "MW-" + strings.ToUpper(hex.EncodeToString(b))
		if err := s.store.CreateAccessCode(ctx, code, programID, maxUses); err != nil {
			return nil, err
		}
		out = append(out, code)
	}
	return out, nil
}

// UploadEligibilityList stores blind-indexed hashes without storing plaintext emails/IDs (MW-ORG-02).
func (s *Service) UploadEligibilityList(ctx context.Context, programID uuid.UUID, identifiers []string) error {
	hashes := make([]string, 0, len(identifiers))
	for _, raw := range identifiers {
		h, err := crypto.BlindIndex(s.bidxKey, strings.ToLower(strings.TrimSpace(raw)))
		if err != nil {
			return err
		}
		hashes = append(hashes, h)
	}
	return s.store.AddEligibilityHashes(ctx, programID, hashes)
}

// Enroll redeems an access code, checks budget cap, enrolls user, and grants employer/sponsored credits (MW-ORG-03).
func (s *Service) Enroll(ctx context.Context, userID uuid.UUID, code string) error {
	orgKind, prog, err := s.store.RedeemAccessCode(ctx, userID, code)
	if err != nil {
		return err
	}
	source := "employer"
	if orgKind == "ngo" {
		source = "sponsored"
	}
	if s.credits != nil {
		exp := time.Now().UTC().Add(30 * 24 * time.Hour)
		_, err := s.credits.Grant(ctx, "user", userID, prog.CreditsPerMember, source, prog.TierCap, "sponsorship", prog.ID.String(), &exp)
		return err
	}
	return nil
}

// GetUtilisation returns aggregate-only stats, suppressing counts when cohort < 10 (MW-ORG-04).
func (s *Service) GetUtilisation(ctx context.Context, actor authz.Actor, orgID uuid.UUID) (UtilisationReport, error) {
	if !actor.HasStaffMFA() || (actor.ActiveRole != authz.RoleOrgAdmin && actor.ActiveRole != authz.RoleOpsAdmin && actor.ActiveRole != authz.RoleSuperAdmin) {
		return UtilisationReport{}, ErrForbidden
	}
	if actor.ActiveRole == authz.RoleOrgAdmin && actor.ScopeOrgID != orgID {
		return UtilisationReport{}, ErrForbidden
	}
	enrolled, sessions, err := s.store.GetUtilisationCounts(ctx, orgID)
	if err != nil {
		return UtilisationReport{}, err
	}
	if enrolled < minCohortForReporting {
		return UtilisationReport{OrgID: orgID, CohortSuppressed: true}, nil
	}
	return UtilisationReport{
		OrgID:            orgID,
		CohortSuppressed: false,
		EnrolledCount:    &enrolled,
		SessionsUsed:     &sessions,
	}, nil
}

// Handler exposes orgs HTTP endpoints.
type Handler struct {
	svc *Service
}

// NewHandler creates an orgs Handler.
func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) PostOrgProgram(c *gin.Context, id uuid.UUID) {
	actor, ok := httpx.ActorFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusUnauthorized, "unauthorized", "Authentication required", nil)
		return
	}
	var req httpx.CreateOrgProgramRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.WriteError(c, http.StatusBadRequest, "invalid_request", "Invalid request body", nil)
		return
	}
	prog, err := h.svc.CreateProgram(c.Request.Context(), actor, id, req.CreditsPerMember, string(req.TierCap), string(req.EligibilityMode), req.BudgetCapCents)
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusCreated, httpx.OrgProgram{
		Id: prog.ID, OrgId: prog.OrgID, CreditsPerMember: prog.CreditsPerMember,
		TierCap: prog.TierCap, EligibilityMode: prog.EligibilityMode, BudgetCapCents: prog.BudgetCapCents,
	})
}

func (h *Handler) PostProgramCodes(c *gin.Context, id uuid.UUID) {
	actor, ok := httpx.ActorFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusUnauthorized, "unauthorized", "Authentication required", nil)
		return
	}
	var req httpx.GenerateCodesRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.WriteError(c, http.StatusBadRequest, "invalid_request", "Invalid request body", nil)
		return
	}
	codes, err := h.svc.GenerateCodes(c.Request.Context(), actor, id, req.Count, req.MaxUses)
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusCreated, httpx.CodeListResponse{Codes: codes})
}

func (h *Handler) PostEnroll(c *gin.Context) {
	actor, ok := httpx.ActorFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusUnauthorized, "unauthorized", "Authentication required", nil)
		return
	}
	var req httpx.EnrollRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.WriteError(c, http.StatusBadRequest, "invalid_request", "Invalid request body", nil)
		return
	}
	if err := h.svc.Enroll(c.Request.Context(), actor.UserID, req.Code); err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusCreated, httpx.StatusResponse{Status: "enrolled"})
}

func (h *Handler) GetOrgUtilisation(c *gin.Context, id uuid.UUID) {
	actor, ok := httpx.ActorFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusUnauthorized, "unauthorized", "Authentication required", nil)
		return
	}
	rep, err := h.svc.GetUtilisation(c.Request.Context(), actor, id)
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, httpx.OrgUtilisationResponse{
		OrgId:            rep.OrgID,
		CohortSuppressed: rep.CohortSuppressed,
		EnrolledCount:    rep.EnrolledCount,
		SessionsUsed:     rep.SessionsUsed,
	})
}

func (h *Handler) writeError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, ErrForbidden):
		httpx.WriteError(c, http.StatusForbidden, "forbidden", "Access denied", nil)
	case errors.Is(err, ErrNotFound):
		httpx.WriteError(c, http.StatusNotFound, "not_found", err.Error(), nil)
	case errors.Is(err, ErrBudgetExceeded), errors.Is(err, ErrInvalidCode):
		httpx.WriteError(c, http.StatusBadRequest, "invalid_request", err.Error(), nil)
	default:
		httpx.WriteError(c, http.StatusInternalServerError, "internal_error", "An unexpected error occurred", nil)
	}
}
