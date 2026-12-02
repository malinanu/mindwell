package orgs

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"net/http"
	"strings"
	"sync"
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
	ErrForbidden     = errors.New("forbidden")
	ErrNotFound      = errors.New("organisation or programme not found")
	ErrBudgetExceeded = errors.New("programme budget cap exceeded")
	ErrInvalidCode   = errors.New("invalid or exhausted access code")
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
	mu          sync.Mutex
	orgs        map[uuid.UUID]Organization
	programs    map[uuid.UUID]Program
	codes       map[string]AccessCode
	eligHashes  map[uuid.UUID]map[string]bool
	enrollments map[uuid.UUID]map[uuid.UUID]bool // programID -> userID -> active
	sessionsByOrg map[uuid.UUID]int
	credits     *entitlements.Service
	bidxKey     []byte
}

// NewService constructs an orgs Service.
func NewService(credits *entitlements.Service, blindIndexKey []byte) *Service {
	return &Service{
		orgs:          make(map[uuid.UUID]Organization),
		programs:      make(map[uuid.UUID]Program),
		codes:         make(map[string]AccessCode),
		eligHashes:    make(map[uuid.UUID]map[string]bool),
		enrollments:   make(map[uuid.UUID]map[uuid.UUID]bool),
		sessionsByOrg: make(map[uuid.UUID]int),
		credits:       credits,
		bidxKey:       blindIndexKey,
	}
}

// CreateOrganization registers an organization.
func (s *Service) CreateOrganization(kind, name string) Organization {
	s.mu.Lock()
	defer s.mu.Unlock()
	o := Organization{ID: uuid.New(), Kind: kind, Name: name}
	s.orgs[o.ID] = o
	return o
}

// CreateProgram creates a programme under orgID.
func (s *Service) CreateProgram(_ context.Context, actor authz.Actor, orgID uuid.UUID, creditsPerMember int, tierCap, eligMode string, budgetCapCents int64) (Program, error) {
	if !actor.HasStaffMFA() || (actor.ActiveRole != authz.RoleOpsAdmin && actor.ActiveRole != authz.RoleFinanceAdmin && actor.ActiveRole != authz.RoleSuperAdmin) {
		return Program{}, ErrForbidden
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.orgs[orgID]; !ok {
		return Program{}, ErrNotFound
	}
	p := Program{
		ID: uuid.New(), OrgID: orgID, CreditsPerMember: creditsPerMember,
		TierCap: tierCap, EligibilityMode: eligMode, BudgetCapCents: budgetCapCents,
	}
	s.programs[p.ID] = p
	return p, nil
}

// GenerateCodes creates count access codes for a programme.
func (s *Service) GenerateCodes(_ context.Context, actor authz.Actor, programID uuid.UUID, count, maxUses int) ([]string, error) {
	if !actor.HasStaffMFA() || (actor.ActiveRole != authz.RoleOrgAdmin && actor.ActiveRole != authz.RoleOpsAdmin && actor.ActiveRole != authz.RoleSuperAdmin) {
		return nil, ErrForbidden
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.programs[programID]; !ok {
		return nil, ErrNotFound
	}
	out := make([]string, 0, count)
	for i := 0; i < count; i++ {
		b := make([]byte, 4)
		_, _ = rand.Read(b)
		code := "MW-" + strings.ToUpper(hex.EncodeToString(b))
		s.codes[code] = AccessCode{Code: code, ProgramID: programID, MaxUses: maxUses}
		out = append(out, code)
	}
	return out, nil
}

// UploadEligibilityList stores blind-indexed hashes without storing plaintext emails/IDs (MW-ORG-02).
func (s *Service) UploadEligibilityList(_ context.Context, programID uuid.UUID, identifiers []string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.eligHashes[programID] == nil {
		s.eligHashes[programID] = make(map[string]bool)
	}
	for _, raw := range identifiers {
		h, err := crypto.BlindIndex(s.bidxKey, strings.ToLower(strings.TrimSpace(raw)))
		if err != nil {
			return err
		}
		s.eligHashes[programID][h] = true
	}
	return nil
}

// Enroll redeems an access code, checks budget cap, enrolls user, and grants employer/sponsored credits (MW-ORG-03).
func (s *Service) Enroll(ctx context.Context, userID uuid.UUID, code string) error {
	s.mu.Lock()
	c, ok := s.codes[strings.ToUpper(strings.TrimSpace(code))]
	if !ok || c.UsedCount >= c.MaxUses {
		s.mu.Unlock()
		return ErrInvalidCode
	}
	prog := s.programs[c.ProgramID]
	org := s.orgs[prog.OrgID]
	estimatedCost := int64(prog.CreditsPerMember) * 300000
	if prog.BudgetCapCents > 0 && prog.SpentCents+estimatedCost > prog.BudgetCapCents {
		s.mu.Unlock()
		return ErrBudgetExceeded
	}
	c.UsedCount++
	s.codes[c.Code] = c
	prog.SpentCents += estimatedCost
	s.programs[prog.ID] = prog
	if s.enrollments[prog.ID] == nil {
		s.enrollments[prog.ID] = make(map[uuid.UUID]bool)
	}
	s.enrollments[prog.ID][userID] = true
	s.mu.Unlock()

	source := "employer"
	if org.Kind == "ngo" {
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
func (s *Service) GetUtilisation(_ context.Context, actor authz.Actor, orgID uuid.UUID) (UtilisationReport, error) {
	if !actor.HasStaffMFA() || (actor.ActiveRole != authz.RoleOrgAdmin && actor.ActiveRole != authz.RoleOpsAdmin && actor.ActiveRole != authz.RoleSuperAdmin) {
		return UtilisationReport{}, ErrForbidden
	}
	if actor.ActiveRole == authz.RoleOrgAdmin && actor.ScopeOrgID != orgID {
		return UtilisationReport{}, ErrForbidden
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	enrolled := 0
	for pid, prog := range s.programs {
		if prog.OrgID == orgID {
			enrolled += len(s.enrollments[pid])
		}
	}
	if enrolled < minCohortForReporting {
		return UtilisationReport{OrgID: orgID, CohortSuppressed: true}, nil
	}
	sessions := s.sessionsByOrg[orgID]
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
