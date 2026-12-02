package notes

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/mindwell-lk/mindwell/services/core/internal/modules/scheduling"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/audit"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/authz"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/crypto"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/httpx"
)

const notesRecordClass = "notes"

var (
	ErrForbidden     = errors.New("forbidden")
	ErrNotFound      = errors.New("clinical note not found")
	ErrAlreadySigned = errors.New("signed notes are immutable; use amend instead")
	ErrNotSigned     = errors.New("only signed notes can be amended")
	ErrDualApproval  = errors.New("legal export requires approval by two distinct super_admins")
)

// NoteRecord stores an encrypted clinical note.
type NoteRecord struct {
	ID             uuid.UUID
	AppointmentID  uuid.UUID
	ClientID       uuid.UUID
	PractitionerID uuid.UUID
	Format         string
	BodyEnc        []byte
	SignedAt       *time.Time
	AmendedFrom    *uuid.UUID
	AmendReason    string
	CreatedAt      time.Time
}

// DecryptedNote is the decrypted view returned to authorized clinicians.
type DecryptedNote struct {
	ID             uuid.UUID
	AppointmentID  uuid.UUID
	ClientID       uuid.UUID
	PractitionerID uuid.UUID
	Format         string
	Body           string
	SignedAt       *time.Time
	AmendedFrom    *uuid.UUID
	AmendReason    string
	CreatedAt      time.Time
}

// LegalExportPackage is a sealed export with SHA-256 manifest requiring 2 super_admin approvals (MW-NOTE-05).
type LegalExportPackage struct {
	ClientID       uuid.UUID
	Approvers      []uuid.UUID
	Notes          []DecryptedNote
	ManifestSHA256 string
	ExportedAt     time.Time
}

// SupervisorChecker checks whether supervisorID supervises practitionerID.
type SupervisorChecker func(ctx context.Context, supervisorID, practitionerID uuid.UUID) bool

// Service manages encrypted SOAP/free clinical notes, signing, amendments, and legal exports.
type Service struct {
	mu           sync.Mutex
	notes        map[uuid.UUID]NoteRecord
	cipher       *crypto.EnvelopeCipher
	sched        *scheduling.Service
	audit        *audit.Writer
	isSupervisor SupervisorChecker
	nowFunc      func() time.Time
}

// NewService constructs a notes Service.
func NewService(cipher *crypto.EnvelopeCipher, sched *scheduling.Service, auditWriter *audit.Writer, isSupervisor SupervisorChecker) *Service {
	if isSupervisor == nil {
		isSupervisor = func(_ context.Context, _, _ uuid.UUID) bool { return false }
	}
	return &Service{
		notes:        make(map[uuid.UUID]NoteRecord),
		cipher:       cipher,
		sched:        sched,
		audit:        auditWriter,
		isSupervisor: isSupervisor,
		nowFunc:      func() time.Time { return time.Now().UTC() },
	}
}

// SaveDraft creates or updates an unsigned encrypted clinical note draft (MW-NOTE-01).
func (s *Service) SaveDraft(ctx context.Context, actor authz.Actor, appointmentID uuid.UUID, format, body string) (DecryptedNote, error) {
	appt, err := s.sched.GetAppointment(ctx, appointmentID)
	if err != nil {
		return DecryptedNote{}, err
	}
	if !authz.CanWriteNotes(actor, appt.PractitionerID) {
		return DecryptedNote{}, ErrForbidden
	}
	enc, err := s.cipher.Encrypt(ctx, notesRecordClass, []byte(body))
	if err != nil {
		return DecryptedNote{}, err
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	for id, existing := range s.notes {
		if existing.AppointmentID == appointmentID && existing.SignedAt == nil {
			existing.Format = format
			existing.BodyEnc = enc
			s.notes[id] = existing
			return DecryptedNote{
				ID: existing.ID, AppointmentID: existing.AppointmentID, ClientID: existing.ClientID,
				PractitionerID: existing.PractitionerID, Format: existing.Format, Body: body, CreatedAt: existing.CreatedAt,
			}, nil
		}
	}

	rec := NoteRecord{
		ID: uuid.New(), AppointmentID: appointmentID, ClientID: appt.ClientID,
		PractitionerID: appt.PractitionerID, Format: format, BodyEnc: enc, CreatedAt: s.nowFunc(),
	}
	s.notes[rec.ID] = rec
	return DecryptedNote{
		ID: rec.ID, AppointmentID: rec.AppointmentID, ClientID: rec.ClientID,
		PractitionerID: rec.PractitionerID, Format: rec.Format, Body: body, CreatedAt: rec.CreatedAt,
	}, nil
}

// Sign freezes a clinical note so its body can never be edited (MW-NOTE-02).
func (s *Service) Sign(ctx context.Context, actor authz.Actor, noteID uuid.UUID, ipHash string) (DecryptedNote, error) {
	s.mu.Lock()
	rec, ok := s.notes[noteID]
	if !ok {
		s.mu.Unlock()
		return DecryptedNote{}, ErrNotFound
	}
	if !authz.CanWriteNotes(actor, rec.PractitionerID) {
		s.mu.Unlock()
		return DecryptedNote{}, ErrForbidden
	}
	if rec.SignedAt != nil {
		s.mu.Unlock()
		return DecryptedNote{}, ErrAlreadySigned
	}
	now := s.nowFunc()
	rec.SignedAt = &now
	s.notes[noteID] = rec
	s.mu.Unlock()

	s.recordAudit(ctx, actor, "notes.sign", "clinical_note", noteID.String(), "", ipHash)
	plain, _ := s.cipher.Decrypt(ctx, notesRecordClass, rec.BodyEnc)
	return DecryptedNote{
		ID: rec.ID, AppointmentID: rec.AppointmentID, ClientID: rec.ClientID,
		PractitionerID: rec.PractitionerID, Format: rec.Format, Body: string(plain),
		SignedAt: rec.SignedAt, AmendedFrom: rec.AmendedFrom, AmendReason: rec.AmendReason, CreatedAt: rec.CreatedAt,
	}, nil
}

// Amend creates a linked new signed version referencing a signed note (MW-NOTE-02).
func (s *Service) Amend(ctx context.Context, actor authz.Actor, noteID uuid.UUID, newBody, reason, ipHash string) (DecryptedNote, error) {
	s.mu.Lock()
	orig, ok := s.notes[noteID]
	s.mu.Unlock()
	if !ok {
		return DecryptedNote{}, ErrNotFound
	}
	if !authz.CanWriteNotes(actor, orig.PractitionerID) {
		return DecryptedNote{}, ErrForbidden
	}
	if orig.SignedAt == nil {
		return DecryptedNote{}, ErrNotSigned
	}
	enc, err := s.cipher.Encrypt(ctx, notesRecordClass, []byte(newBody))
	if err != nil {
		return DecryptedNote{}, err
	}
	now := s.nowFunc()
	origID := orig.ID
	amended := NoteRecord{
		ID: uuid.New(), AppointmentID: orig.AppointmentID, ClientID: orig.ClientID,
		PractitionerID: orig.PractitionerID, Format: orig.Format, BodyEnc: enc,
		SignedAt: &now, AmendedFrom: &origID, AmendReason: reason, CreatedAt: now,
	}
	s.mu.Lock()
	s.notes[amended.ID] = amended
	s.mu.Unlock()

	s.recordAudit(ctx, actor, "notes.amend", "clinical_note", amended.ID.String(), reason, ipHash)
	return DecryptedNote{
		ID: amended.ID, AppointmentID: amended.AppointmentID, ClientID: amended.ClientID,
		PractitionerID: amended.PractitionerID, Format: amended.Format, Body: newBody,
		SignedAt: amended.SignedAt, AmendedFrom: amended.AmendedFrom, AmendReason: amended.AmendReason, CreatedAt: amended.CreatedAt,
	}, nil
}

// ListForClient returns decrypted notes authorized for actor and audits every read (MW-NOTE-03).
func (s *Service) ListForClient(ctx context.Context, actor authz.Actor, clientID uuid.UUID, breakGlass bool, ipHash string) ([]DecryptedNote, error) {
	s.mu.Lock()
	var matching []NoteRecord
	for _, n := range s.notes {
		if n.ClientID == clientID {
			matching = append(matching, n)
		}
	}
	s.mu.Unlock()

	var out []DecryptedNote
	for _, n := range matching {
		isSup := actor.ActiveRole == authz.RoleClinicalSupervisor && s.isSupervisor(ctx, actor.UserID, n.PractitionerID)
		if !authz.CanReadNotes(actor, n.PractitionerID, isSup, breakGlass) {
			continue
		}
		plain, err := s.cipher.Decrypt(ctx, notesRecordClass, n.BodyEnc)
		if err != nil {
			return nil, err
		}
		out = append(out, DecryptedNote{
			ID: n.ID, AppointmentID: n.AppointmentID, ClientID: n.ClientID,
			PractitionerID: n.PractitionerID, Format: n.Format, Body: string(plain),
			SignedAt: n.SignedAt, AmendedFrom: n.AmendedFrom, AmendReason: n.AmendReason, CreatedAt: n.CreatedAt,
		})
	}
	if len(matching) > 0 && len(out) == 0 {
		s.recordAudit(ctx, actor, "notes.read_denied", "client", clientID.String(), "", ipHash)
		return nil, ErrForbidden
	}
	s.recordAudit(ctx, actor, "notes.read", "client", clientID.String(), "", ipHash)
	return out, nil
}

// LegalExport builds a sealed SHA-256 export package requiring two distinct super_admins (MW-NOTE-05).
func (s *Service) LegalExport(ctx context.Context, approver1, approver2 authz.Actor, clientID uuid.UUID, ipHash string) (LegalExportPackage, error) {
	if approver1.ActiveRole != authz.RoleSuperAdmin || approver2.ActiveRole != authz.RoleSuperAdmin ||
		!approver1.HasStaffMFA() || !approver2.HasStaffMFA() || approver1.UserID == approver2.UserID {
		return LegalExportPackage{}, ErrDualApproval
	}
	notesList, err := s.ListForClient(ctx, approver1, clientID, true, ipHash)
	if err != nil && !errors.Is(err, ErrForbidden) {
		return LegalExportPackage{}, err
	}
	raw, _ := json.Marshal(notesList)
	sum := sha256.Sum256(raw)
	s.recordAudit(ctx, approver1, "notes.legal_export", "client", clientID.String(), "dual_approved", ipHash)
	return LegalExportPackage{
		ClientID:       clientID,
		Approvers:      []uuid.UUID{approver1.UserID, approver2.UserID},
		Notes:          notesList,
		ManifestSHA256: hex.EncodeToString(sum[:]),
		ExportedAt:     s.nowFunc(),
	}, nil
}

func (s *Service) recordAudit(ctx context.Context, actor authz.Actor, action, entity, entityID, reason, ipHash string) {
	if s.audit == nil {
		return
	}
	_, _ = s.audit.Record(ctx, audit.Input{
		ActorID: actor.UserID, ActorRole: string(actor.ActiveRole), Action: action,
		Entity: entity, EntityID: entityID, Reason: reason, IPHash: ipHash,
	})
}

// Handler exposes clinical notes HTTP endpoints.
type Handler struct {
	svc *Service
}

// NewHandler creates a notes Handler.
func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) GetClientNotes(c *gin.Context, id uuid.UUID) {
	actor, ok := httpx.ActorFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusUnauthorized, "unauthorized", "Authentication required", nil)
		return
	}
	list, err := h.svc.ListForClient(c.Request.Context(), actor, id, false, hashIP(c.ClientIP()))
	if err != nil {
		if errors.Is(err, ErrForbidden) {
			httpx.WriteError(c, http.StatusForbidden, "forbidden", err.Error(), nil)
			return
		}
		httpx.WriteError(c, http.StatusInternalServerError, "internal_error", "Failed to load notes", nil)
		return
	}
	out := make([]httpx.ClinicalNote, 0, len(list))
	for _, n := range list {
		out = append(out, mapNote(n))
	}
	c.JSON(http.StatusOK, httpx.ClinicalNoteListResponse{Notes: out})
}

func (h *Handler) PostAppointmentNotes(c *gin.Context, id uuid.UUID) {
	actor, ok := httpx.ActorFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusUnauthorized, "unauthorized", "Authentication required", nil)
		return
	}
	var req httpx.SaveNoteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.WriteError(c, http.StatusBadRequest, "invalid_request", "Invalid request body", nil)
		return
	}
	note, err := h.svc.SaveDraft(c.Request.Context(), actor, id, string(req.Format), req.Body)
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusCreated, mapNote(note))
}

func (h *Handler) PostNoteSign(c *gin.Context, id uuid.UUID) {
	actor, ok := httpx.ActorFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusUnauthorized, "unauthorized", "Authentication required", nil)
		return
	}
	note, err := h.svc.Sign(c.Request.Context(), actor, id, hashIP(c.ClientIP()))
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, mapNote(note))
}

func (h *Handler) PostNoteAmend(c *gin.Context, id uuid.UUID) {
	actor, ok := httpx.ActorFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusUnauthorized, "unauthorized", "Authentication required", nil)
		return
	}
	var req httpx.AmendNoteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.WriteError(c, http.StatusBadRequest, "invalid_request", "Invalid request body", nil)
		return
	}
	note, err := h.svc.Amend(c.Request.Context(), actor, id, req.Body, req.Reason, hashIP(c.ClientIP()))
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusCreated, mapNote(note))
}

func (h *Handler) writeError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, ErrForbidden):
		httpx.WriteError(c, http.StatusForbidden, "forbidden", err.Error(), nil)
	case errors.Is(err, ErrNotFound), errors.Is(err, scheduling.ErrNotFound):
		httpx.WriteError(c, http.StatusNotFound, "not_found", err.Error(), nil)
	case errors.Is(err, ErrAlreadySigned), errors.Is(err, ErrNotSigned):
		httpx.WriteError(c, http.StatusConflict, "conflict", err.Error(), nil)
	default:
		httpx.WriteError(c, http.StatusInternalServerError, "internal_error", "An unexpected error occurred", nil)
	}
}

func mapNote(n DecryptedNote) httpx.ClinicalNote {
	var reason *string
	if strings.TrimSpace(n.AmendReason) != "" {
		r := n.AmendReason
		reason = &r
	}
	return httpx.ClinicalNote{
		Id:             n.ID,
		AppointmentId:  n.AppointmentID,
		ClientId:       n.ClientID,
		PractitionerId: n.PractitionerID,
		Format:         n.Format,
		Body:           n.Body,
		SignedAt:       n.SignedAt,
		AmendedFrom:    n.AmendedFrom,
		AmendReason:    reason,
		CreatedAt:      n.CreatedAt,
	}
}

func hashIP(ip string) string {
	if ip == "" {
		return ""
	}
	sum := sha256.Sum256([]byte(ip))
	return hex.EncodeToString(sum[:])
}
