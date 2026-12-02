package consent

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/audit"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/authz"
)

var (
	ErrConsentRequired = errors.New("required consents are missing or outdated")
)

// RequiredClientConsentKinds lists the mandatory consent kinds before intake or booking.
// TODO(MW-Q-03): Confirm final confidentiality/crisis disclosure wording with legal & clinical advisors.
var RequiredClientConsentKinds = []string{"terms", "privacy", "telehealth", "emergency_notice"}

// Status describes whether a user has accepted all latest required consent documents.
type Status struct {
	Complete     bool
	MissingKinds []string
}

// Service manages versioned consent documents and user consent checks.
type Service struct {
	store Store
	audit *audit.Writer
}

// NewService creates a consent Service.
func NewService(store Store, auditWriter *audit.Writer) *Service {
	return &Service{store: store, audit: auditWriter}
}

// PublishDocument publishes a new immutable version of a consent document.
func (s *Service) PublishDocument(ctx context.Context, actor authz.Actor, kind, locale, title, bodyMD string) (Document, error) {
	doc, err := s.store.PublishDocument(ctx, kind, locale, title, bodyMD, actor.UserID)
	if err != nil {
		return Document{}, err
	}
	if s.audit != nil {
		_, _ = s.audit.Record(ctx, audit.Input{
			ActorID:   actor.UserID,
			ActorRole: string(actor.ActiveRole),
			Action:    "consent.publish",
			Entity:    "consent_document",
			EntityID:  doc.ID.String(),
		})
	}
	return doc, nil
}

// ListLatestDocuments returns the latest published consent documents filtered by kind and locale.
func (s *Service) ListLatestDocuments(ctx context.Context, kind, locale string) ([]Document, error) {
	return s.store.ListLatestDocuments(ctx, kind, locale)
}

// AcceptConsents records acceptance for each given document ID and returns updated status.
func (s *Service) AcceptConsents(ctx context.Context, userID uuid.UUID, role authz.Role, docIDs []uuid.UUID, ipHash string) (Status, error) {
	locale := "en"
	for _, id := range docIDs {
		doc, err := s.store.GetDocumentByID(ctx, id)
		if err != nil {
			return Status{}, err
		}
		locale = doc.Locale
		if err := s.store.RecordAcceptance(ctx, userID, id, ipHash); err != nil {
			return Status{}, err
		}
		if s.audit != nil {
			_, _ = s.audit.Record(ctx, audit.Input{
				ActorID:   userID,
				ActorRole: string(role),
				Action:    "consent.accept",
				Entity:    "consent_document",
				EntityID:  id.String(),
				IPHash:    ipHash,
			})
		}
	}
	return s.CheckStatus(ctx, userID, locale)
}

// CheckStatus checks whether the user has accepted the latest published version of every required consent kind.
func (s *Service) CheckStatus(ctx context.Context, userID uuid.UUID, locale string) (Status, error) {
	if locale == "" {
		locale = "en"
	}
	latestDocs, err := s.store.ListLatestDocuments(ctx, "", locale)
	if err != nil {
		return Status{}, err
	}
	latestByKind := make(map[string]Document, len(latestDocs))
	for _, d := range latestDocs {
		latestByKind[d.Kind] = d
	}

	accepted, err := s.store.ListActiveUserConsents(ctx, userID)
	if err != nil {
		return Status{}, err
	}
	acceptedDocIDs := make(map[uuid.UUID]bool, len(accepted))
	for _, a := range accepted {
		acceptedDocIDs[a.DocumentID] = true
	}

	var missing []string
	for _, kind := range RequiredClientConsentKinds {
		doc, ok := latestByKind[kind]
		if !ok {
			missing = append(missing, kind)
			continue
		}
		if !acceptedDocIDs[doc.ID] {
			missing = append(missing, kind)
		}
	}
	return Status{
		Complete:     len(missing) == 0,
		MissingKinds: missing,
	}, nil
}

// RequireCurrentConsent enforces the consent gate for downstream intake and booking calls.
func (s *Service) RequireCurrentConsent(ctx context.Context, userID uuid.UUID, locale string) error {
	st, err := s.CheckStatus(ctx, userID, locale)
	if err != nil {
		return err
	}
	if !st.Complete {
		return ErrConsentRequired
	}
	return nil
}
