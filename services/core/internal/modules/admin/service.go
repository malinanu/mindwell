package admin

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"
	"github.com/mindwell-lk/mindwell/services/core/internal/modules/consent"
	"github.com/mindwell-lk/mindwell/services/core/internal/modules/identity"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/audit"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/authz"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/crypto"
)

var (
	ErrForbidden    = errors.New("forbidden for active role")
	ErrInvalidInput = errors.New("invalid input")
)

// UserSummary is the non-clinical metadata view of a user for admin staff.
type UserSummary struct {
	ID         uuid.UUID
	Status     string
	Locale     string
	Roles      []string
	MFAEnabled bool
	CreatedAt  string
}

// Service coordinates admin operations across identity, consent, config, and audit logs.
type Service struct {
	store         Store
	idStore       identity.Store
	idCache       identity.Cache
	consent       *consent.Service
	blindIndexKey []byte
	audit         *audit.Writer
}

// NewService constructs an admin Service.
func NewService(
	store Store,
	idStore identity.Store,
	idCache identity.Cache,
	consentSvc *consent.Service,
	blindIndexKey []byte,
	auditWriter *audit.Writer,
) *Service {
	return &Service{
		store:         store,
		idStore:       idStore,
		idCache:       idCache,
		consent:       consentSvc,
		blindIndexKey: blindIndexKey,
		audit:         auditWriter,
	}
}

// SearchUsers searches users by exact email or phone using blind indexes.
func (s *Service) SearchUsers(ctx context.Context, actor authz.Actor, query, ipHash string) ([]identity.UserRecord, [][]authz.Role, []bool, error) {
	if !canManageUsers(actor) {
		return nil, nil, nil, ErrForbidden
	}
	q := strings.TrimSpace(query)
	if q == "" {
		return nil, nil, nil, nil
	}
	var user identity.UserRecord
	var err error
	if strings.Contains(q, "@") {
		bidx, berr := crypto.BlindIndex(s.blindIndexKey, strings.ToLower(q))
		if berr != nil {
			return nil, nil, nil, berr
		}
		user, err = s.idStore.GetUserByEmailBidx(ctx, bidx)
	} else {
		p := strings.ReplaceAll(strings.ReplaceAll(q, " ", ""), "-", "")
		if strings.HasPrefix(p, "0") && len(p) == 10 {
			p = "+94" + p[1:]
		}
		bidx, berr := crypto.BlindIndex(s.blindIndexKey, p)
		if berr != nil {
			return nil, nil, nil, berr
		}
		user, err = s.idStore.GetUserByPhoneBidx(ctx, bidx)
	}
	if err != nil {
		if errors.Is(err, identity.ErrNotFound) {
			return nil, nil, nil, nil
		}
		return nil, nil, nil, err
	}
	roles, _ := s.idStore.ListUserRoles(ctx, user.ID)
	roleList := make([]authz.Role, 0, len(roles))
	for _, r := range roles {
		roleList = append(roleList, r.Role)
	}
	f, err := s.idStore.GetMFAFactor(ctx, user.ID, "totp")
	mfaEnabled := err == nil && f.VerifiedAt != nil

	s.recordAudit(ctx, actor, "admin.user_search", "user", user.ID.String(), "", ipHash)
	return []identity.UserRecord{user}, [][]authz.Role{roleList}, []bool{mfaEnabled}, nil
}

// SuspendUser suspends or reactivates a user account and revokes sessions when suspended.
func (s *Service) SuspendUser(ctx context.Context, actor authz.Actor, targetUserID uuid.UUID, suspended bool, reason, ipHash string) error {
	if !canManageUsers(actor) {
		return ErrForbidden
	}
	status := "active"
	action := "admin.user_reactivate"
	if suspended {
		status = "suspended"
		action = "admin.user_suspend"
	}
	if err := s.idStore.UpdateUserStatus(ctx, targetUserID, status); err != nil {
		return err
	}
	if suspended {
		if sessions, err := s.idStore.ListActiveSessionsByUser(ctx, targetUserID); err == nil {
			for _, sess := range sessions {
				_ = s.idCache.DeleteSession(ctx, sess.TokenHash)
			}
		}
		_ = s.idStore.RevokeAllUserSessions(ctx, targetUserID)
	}
	s.recordAudit(ctx, actor, action, "user", targetUserID.String(), reason, ipHash)
	return nil
}

// ResetUserMFA clears a user's MFA factors and revokes active sessions.
func (s *Service) ResetUserMFA(ctx context.Context, actor authz.Actor, targetUserID uuid.UUID, ipHash string) error {
	if !canManageUsers(actor) {
		return ErrForbidden
	}
	if err := s.idStore.DeleteUserMFAFactors(ctx, targetUserID); err != nil {
		return err
	}
	if sessions, err := s.idStore.ListActiveSessionsByUser(ctx, targetUserID); err == nil {
		for _, sess := range sessions {
			_ = s.idCache.DeleteSession(ctx, sess.TokenHash)
		}
	}
	_ = s.idStore.RevokeAllUserSessions(ctx, targetUserID)
	s.recordAudit(ctx, actor, "admin.user_reset_mfa", "user", targetUserID.String(), "", ipHash)
	return nil
}

// ListUserSessions returns active sessions for a target user.
func (s *Service) ListUserSessions(ctx context.Context, actor authz.Actor, targetUserID uuid.UUID, ipHash string) ([]identity.SessionRecord, error) {
	if !canManageUsers(actor) {
		return nil, ErrForbidden
	}
	s.recordAudit(ctx, actor, "admin.user_sessions_view", "user", targetUserID.String(), "", ipHash)
	return s.idStore.ListActiveSessionsByUser(ctx, targetUserID)
}

// PublishConsentDocument publishes a new immutable consent document version.
func (s *Service) PublishConsentDocument(ctx context.Context, actor authz.Actor, kind, locale, title, bodyMD string) (consent.Document, error) {
	if !canManageConfig(actor, "consent_documents") {
		return consent.Document{}, ErrForbidden
	}
	return s.consent.PublishDocument(ctx, actor, kind, locale, title, bodyMD)
}

// ListConfigs returns all platform configuration entries.
func (s *Service) ListConfigs(ctx context.Context, actor authz.Actor) ([]ConfigEntry, error) {
	if !canReadConfig(actor) {
		return nil, ErrForbidden
	}
	return s.store.ListConfigs(ctx)
}

// UpdateConfig updates a versioned platform configuration key and writes an audit row.
func (s *Service) UpdateConfig(ctx context.Context, actor authz.Actor, key string, value map[string]any, reason, ipHash string) (ConfigEntry, error) {
	if !canManageConfig(actor, key) {
		return ConfigEntry{}, ErrForbidden
	}
	if strings.TrimSpace(key) == "" {
		return ConfigEntry{}, ErrInvalidInput
	}
	entry, err := s.store.UpsertConfig(ctx, key, value, reason, actor.UserID)
	if err != nil {
		return ConfigEntry{}, err
	}
	s.recordAudit(ctx, actor, "admin.config_update", "platform_config", key, reason, ipHash)
	return entry, nil
}

// QueryAuditLog queries audit entries and audits the viewer access itself.
func (s *Service) QueryAuditLog(ctx context.Context, actor authz.Actor, filter AuditFilter, ipHash string) ([]audit.Entry, error) {
	if !canViewAuditLog(actor) {
		return nil, ErrForbidden
	}
	entries, err := s.store.QueryAuditLog(ctx, filter)
	if err != nil {
		return nil, err
	}
	s.recordAudit(ctx, actor, "admin.audit_log_view", "audit_log", "query", filter.Entity, ipHash)
	return entries, nil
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

// GetConfigValue returns a stored platform config value by key for internal module reads.
func (s *Service) GetConfigValue(ctx context.Context, key string) (map[string]any, bool) {
	cfgs, err := s.store.ListConfigs(ctx)
	if err != nil {
		return nil, false
	}
	for _, c := range cfgs {
		if c.Key == key {
			return c.Value, true
		}
	}
	return nil, false
}

func canManageUsers(actor authz.Actor) bool {
	if !actor.HasStaffMFA() {
		return false
	}
	return actor.ActiveRole == authz.RoleOpsAdmin || actor.ActiveRole == authz.RoleSuperAdmin
}

func canReadConfig(actor authz.Actor) bool {
	if !actor.HasStaffMFA() {
		return false
	}
	switch actor.ActiveRole {
	case authz.RoleOpsAdmin, authz.RoleFinanceAdmin, authz.RoleClinicalSupervisor, authz.RoleSuperAdmin:
		return true
	default:
		return false
	}
}

func canManageConfig(actor authz.Actor, key string) bool {
	if !actor.HasStaffMFA() {
		return false
	}
	switch actor.ActiveRole {
	case authz.RoleSuperAdmin:
		return true
	case authz.RoleOpsAdmin:
		return key != "keyword_lists"
	case authz.RoleClinicalSupervisor:
		return key == "keyword_lists"
	case authz.RoleFinanceAdmin:
		return key == "plans"
	default:
		return false
	}
}

func canViewAuditLog(actor authz.Actor) bool {
	if !actor.HasStaffMFA() {
		return false
	}
	return actor.ActiveRole == authz.RoleOpsAdmin || actor.ActiveRole == authz.RoleSuperAdmin
}
