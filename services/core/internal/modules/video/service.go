package video

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/mindwell-lk/mindwell/services/core/internal/modules/scheduling"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/authz"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/httpx"
)

const (
	joinBefore = 10 * time.Minute
	joinAfter  = 15 * time.Minute
)

var (
	ErrForbidden     = errors.New("not a participant of this appointment")
	ErrOutsideWindow = errors.New("call join window is 10 minutes before start to 15 minutes after end")
)

// CallSession records LiveKit room attendance for no-show and payout tracking.
type CallSession struct {
	AppointmentID uuid.UUID
	LiveKitRoom   string
	StartedAt     *time.Time
	EndedAt       *time.Time
	Participants  map[string]bool
}

// Service mints LiveKit JWT tokens and processes attendance webhooks.
type Service struct {
	mu           sync.Mutex
	sessions     map[string]*CallSession
	sched        *scheduling.Service
	livekitURL   string
	apiKey       string
	apiSecret    string
	nowFunc      func() time.Time
}

// NewService constructs a video Service.
func NewService(sched *scheduling.Service, livekitURL, apiKey, apiSecret string) *Service {
	if livekitURL == "" {
		livekitURL = "ws://localhost:7880"
	}
	if apiKey == "" {
		apiKey = "devkey"
	}
	if apiSecret == "" {
		apiSecret = "secret"
	}
	return &Service{
		sessions:   make(map[string]*CallSession),
		sched:      sched,
		livekitURL: livekitURL,
		apiKey:     apiKey,
		apiSecret:  apiSecret,
		nowFunc:    func() time.Time { return time.Now().UTC() },
	}
}

// JoinResponse contains the short-lived LiveKit token and room metadata.
type JoinResponse struct {
	Token      string
	LiveKitURL string
	RoomName   string
	ExpiresAt  time.Time
}

// Join verifies participant authorization and time window (10m before to 15m after), then mints a LiveKit JWT.
func (s *Service) Join(ctx context.Context, actor authz.Actor, appointmentID uuid.UUID) (JoinResponse, error) {
	appt, err := s.sched.GetAppointment(ctx, appointmentID)
	if err != nil {
		return JoinResponse{}, err
	}
	if !authz.CanJoinCall(actor, appt.ClientID, appt.PractitionerID, uuid.Nil) {
		return JoinResponse{}, ErrForbidden
	}
	now := s.nowFunc()
	if now.Before(appt.StartsAt.Add(-joinBefore)) || now.After(appt.EndsAt.Add(joinAfter)) {
		return JoinResponse{}, ErrOutsideWindow
	}
	roomName := "appt_" + appt.ID.String()
	exp := appt.EndsAt.Add(joinAfter)
	if exp.Sub(now) > 2*time.Hour {
		exp = now.Add(2 * time.Hour)
	}
	tok, err := mintLiveKitJWT(s.apiKey, s.apiSecret, actor.UserID.String(), roomName, now, exp)
	if err != nil {
		return JoinResponse{}, err
	}

	s.mu.Lock()
	if _, ok := s.sessions[roomName]; !ok {
		s.sessions[roomName] = &CallSession{
			AppointmentID: appt.ID,
			LiveKitRoom:   roomName,
			Participants:  make(map[string]bool),
		}
	}
	s.mu.Unlock()

	return JoinResponse{
		Token:      tok,
		LiveKitURL: s.livekitURL,
		RoomName:   roomName,
		ExpiresAt:  exp,
	}, nil
}

// HandleWebhook records participant join/leave attendance in call_sessions.
func (s *Service) HandleWebhook(_ context.Context, event, roomName, participantID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	cs, ok := s.sessions[roomName]
	if !ok {
		return
	}
	now := s.nowFunc()
	switch event {
	case "participant_joined":
		if cs.StartedAt == nil {
			cs.StartedAt = &now
		}
		if participantID != "" {
			cs.Participants[participantID] = true
		}
	case "room_finished":
		cs.EndedAt = &now
	}
}

// JoinedAppointments returns a set of appointment IDs where at least one participant joined.
func (s *Service) JoinedAppointments() map[uuid.UUID]bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make(map[uuid.UUID]bool)
	for _, cs := range s.sessions {
		if len(cs.Participants) > 0 || cs.StartedAt != nil {
			out[cs.AppointmentID] = true
		}
	}
	return out
}

func mintLiveKitJWT(apiKey, apiSecret, identity, room string, now, exp time.Time) (string, error) {
	headerRaw, _ := json.Marshal(map[string]string{"alg": "HS256", "typ": "JWT"})
	claimsRaw, err := json.Marshal(map[string]any{
		"iss": apiKey,
		"sub": identity,
		"nbf": now.Unix(),
		"exp": exp.Unix(),
		"video": map[string]any{
			"roomJoin":       true,
			"room":           room,
			"canPublish":     true,
			"canSubscribe":   true,
			"canPublishData": true,
		},
	})
	if err != nil {
		return "", err
	}
	signingInput := base64.RawURLEncoding.EncodeToString(headerRaw) + "." + base64.RawURLEncoding.EncodeToString(claimsRaw)
	mac := hmac.New(sha256.New, []byte(apiSecret))
	_, _ = mac.Write([]byte(signingInput))
	sig := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	return signingInput + "." + sig, nil
}

// Handler exposes video HTTP endpoints.
type Handler struct {
	svc *Service
}

// NewHandler creates a video Handler.
func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) PostAppointmentJoin(c *gin.Context, id uuid.UUID) {
	actor, ok := httpx.ActorFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusUnauthorized, "unauthorized", "Authentication required", nil)
		return
	}
	res, err := h.svc.Join(c.Request.Context(), actor, id)
	if err != nil {
		switch {
		case errors.Is(err, ErrForbidden):
			httpx.WriteError(c, http.StatusForbidden, "forbidden", err.Error(), nil)
		case errors.Is(err, ErrOutsideWindow):
			httpx.WriteError(c, http.StatusForbidden, "outside_window", err.Error(), nil)
		case errors.Is(err, scheduling.ErrNotFound):
			httpx.WriteError(c, http.StatusNotFound, "not_found", "Appointment not found", nil)
		default:
			httpx.WriteError(c, http.StatusInternalServerError, "internal_error", "Failed to join call", nil)
		}
		return
	}
	c.JSON(http.StatusOK, httpx.JoinCallResponse{
		Token:      res.Token,
		LivekitUrl: res.LiveKitURL,
		RoomName:   res.RoomName,
		ExpiresAt:  res.ExpiresAt,
	})
}

func (h *Handler) PostLivekitWebhook(c *gin.Context) {
	var req httpx.LiveKitWebhookRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.WriteError(c, http.StatusBadRequest, "invalid_request", "Invalid webhook payload", nil)
		return
	}
	pid := ""
	if req.ParticipantId != nil {
		pid = *req.ParticipantId
	}
	h.svc.HandleWebhook(c.Request.Context(), req.Event, req.RoomName, pid)
	c.JSON(http.StatusOK, httpx.StatusResponse{Status: "ok"})
}
