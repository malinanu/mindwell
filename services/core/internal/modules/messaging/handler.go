package messaging

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/httpx"
)

// Handler exposes messaging room endpoints.
type Handler struct {
	svc *Service
}

// NewHandler creates a messaging Handler.
func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) GetRooms(c *gin.Context) {
	actor, ok := httpx.ActorFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusUnauthorized, "unauthorized", "Authentication required", nil)
		return
	}
	rooms, unreads := h.svc.ListRooms(c.Request.Context(), actor)
	out := make([]httpx.RoomSummary, 0, len(rooms))
	for _, r := range rooms {
		out = append(out, httpx.RoomSummary{
			Id:             r.ID,
			ClientId:       r.ClientID,
			PractitionerId: r.PractitionerID,
			Active:         r.Active,
			UnreadCount:    unreads[r.ID],
			CreatedAt:      r.CreatedAt,
		})
	}
	c.JSON(http.StatusOK, httpx.RoomListResponse{Rooms: out})
}

func (h *Handler) GetRoomMessages(c *gin.Context, id uuid.UUID, _ httpx.GetRoomMessagesParams) {
	actor, ok := httpx.ActorFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusUnauthorized, "unauthorized", "Authentication required", nil)
		return
	}
	msgs, err := h.svc.ListMessages(c.Request.Context(), actor, id, hashIP(c.ClientIP()))
	if err != nil {
		h.writeError(c, err)
		return
	}
	out := make([]httpx.RoomMessage, 0, len(msgs))
	for _, m := range msgs {
		out = append(out, httpx.RoomMessage{
			Id:        m.ID,
			RoomId:    m.RoomID,
			SenderId:  m.SenderID,
			Kind:      m.Kind,
			Body:      m.Body,
			CreatedAt: m.CreatedAt,
		})
	}
	c.JSON(http.StatusOK, httpx.MessageListResponse{Messages: out})
}

func (h *Handler) PostRoomMessages(c *gin.Context, id uuid.UUID) {
	actor, ok := httpx.ActorFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusUnauthorized, "unauthorized", "Authentication required", nil)
		return
	}
	var req httpx.SendMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.WriteError(c, http.StatusBadRequest, "invalid_request", "Invalid request body", nil)
		return
	}
	kind := "text"
	if req.Kind != nil {
		kind = string(*req.Kind)
	}
	msg, err := h.svc.SendMessage(c.Request.Context(), actor, id, kind, req.Body, hashIP(c.ClientIP()))
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusCreated, httpx.RoomMessage{
		Id:        msg.ID,
		RoomId:    msg.RoomID,
		SenderId:  msg.SenderID,
		Kind:      msg.Kind,
		Body:      msg.Body,
		CreatedAt: msg.CreatedAt,
	})
}

func (h *Handler) writeError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, ErrForbidden):
		httpx.WriteError(c, http.StatusForbidden, "forbidden", err.Error(), nil)
	case errors.Is(err, ErrNotFound):
		httpx.WriteError(c, http.StatusNotFound, "not_found", "Room not found", nil)
	case errors.Is(err, ErrMessageTooLong), errors.Is(err, ErrRoomInactive):
		httpx.WriteError(c, http.StatusBadRequest, "invalid_request", err.Error(), nil)
	default:
		httpx.WriteError(c, http.StatusInternalServerError, "internal_error", "An unexpected error occurred", nil)
	}
}

func hashIP(ip string) string {
	if ip == "" {
		return ""
	}
	sum := sha256.Sum256([]byte(ip))
	return hex.EncodeToString(sum[:])
}
