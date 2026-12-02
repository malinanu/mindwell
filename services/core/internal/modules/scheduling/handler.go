package scheduling

import (
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/mindwell-lk/mindwell/services/core/internal/modules/entitlements"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/httpx"
)

// Handler exposes scheduling HTTP handlers.
type Handler struct {
	svc *Service
}

// NewHandler creates a scheduling Handler.
func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) PutPractitionerAvailability(c *gin.Context) {
	actor, ok := httpx.ActorFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusUnauthorized, "unauthorized", "Authentication required", nil)
		return
	}
	var req httpx.UpdateAvailabilityRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.WriteError(c, http.StatusBadRequest, "invalid_request", "Invalid request body", nil)
		return
	}
	rules := make([]AvailabilityRule, 0, len(req.Rules))
	for _, r := range req.Rules {
		rules = append(rules, AvailabilityRule{
			Weekday:  r.Weekday,
			StartMin: r.StartMin,
			EndMin:   r.EndMin,
			TZ:       r.Tz,
		})
	}
	h.svc.SetAvailability(c.Request.Context(), actor.UserID, rules)
	c.JSON(http.StatusOK, httpx.StatusResponse{Status: "ok"})
}

func (h *Handler) GetPractitionerSlots(c *gin.Context, id uuid.UUID, params httpx.GetPractitionerSlotsParams) {
	var from, to time.Time
	if params.From != nil {
		from = *params.From
	}
	if params.To != nil {
		to = *params.To
	}
	dur := 50
	if params.DurationMin != nil {
		dur = int(*params.DurationMin)
	}
	slots := h.svc.GenerateSlots(c.Request.Context(), id, from, to, dur)
	out := make([]httpx.TimeSlot, 0, len(slots))
	for _, s := range slots {
		out = append(out, httpx.TimeSlot{StartsAt: s.StartsAt, EndsAt: s.EndsAt})
	}
	c.JSON(http.StatusOK, httpx.SlotListResponse{Slots: out})
}

func (h *Handler) GetAppointments(c *gin.Context) {
	actor, ok := httpx.ActorFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusUnauthorized, "unauthorized", "Authentication required", nil)
		return
	}
	list := h.svc.ListForUser(c.Request.Context(), actor.UserID)
	out := make([]httpx.Appointment, 0, len(list))
	for _, a := range list {
		out = append(out, mapAppointment(a))
	}
	c.JSON(http.StatusOK, httpx.AppointmentListResponse{Appointments: out})
}

func (h *Handler) PostAppointments(c *gin.Context, params httpx.PostAppointmentsParams) {
	actor, ok := httpx.ActorFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusUnauthorized, "unauthorized", "Authentication required", nil)
		return
	}
	var req httpx.BookAppointmentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.WriteError(c, http.StatusBadRequest, "invalid_request", "Invalid request body", nil)
		return
	}
	idemKey := ""
	if params.IdempotencyKey != nil {
		idemKey = *params.IdempotencyKey
	}
	appt, err := h.svc.Book(c.Request.Context(), actor.UserID, req.PractitionerId, req.StartsAt, req.EndsAt, string(req.Modality), idemKey)
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusCreated, mapAppointment(appt))
}

func (h *Handler) PostAppointmentCancel(c *gin.Context, id uuid.UUID) {
	actor, ok := httpx.ActorFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusUnauthorized, "unauthorized", "Authentication required", nil)
		return
	}
	var req httpx.CancelAppointmentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.WriteError(c, http.StatusBadRequest, "invalid_request", "Invalid request body", nil)
		return
	}
	appt, err := h.svc.Cancel(c.Request.Context(), actor, id, req.Reason)
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, mapAppointment(appt))
}

// GetCalendarIcs exports a neutral ICS feed with no clinical or practitioner details (MW-SCH-08).
func (h *Handler) GetCalendarIcs(c *gin.Context) {
	actor, ok := httpx.ActorFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusUnauthorized, "unauthorized", "Authentication required", nil)
		return
	}
	list := h.svc.ListForUser(c.Request.Context(), actor.UserID)
	out := "BEGIN:VCALENDAR\r\nVERSION:2.0\r\nPRODID:-//MindWell Sri Lanka//Calendar//EN\r\n"
	for _, a := range list {
		if a.Status != "booked" {
			continue
		}
		out += "BEGIN:VEVENT\r\nUID:" + a.ID.String() + "@mindwell.lk\r\n" +
			"DTSTART:" + a.StartsAt.UTC().Format("20060102T150405Z") + "\r\n" +
			"DTEND:" + a.EndsAt.UTC().Format("20060102T150405Z") + "\r\n" +
			"SUMMARY:MindWell session\r\nEND:VEVENT\r\n"
	}
	out += "END:VCALENDAR\r\n"
	c.Data(http.StatusOK, "text/calendar; charset=utf-8", []byte(out))
}

func (h *Handler) writeError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, ErrSlotConflict):
		httpx.WriteError(c, http.StatusConflict, "slot_conflict", err.Error(), nil)
	case errors.Is(err, entitlements.ErrInsufficientCredits):
		httpx.WriteError(c, http.StatusPaymentRequired, "insufficient_credits", err.Error(), nil)
	case errors.Is(err, ErrInvalidSlot):
		httpx.WriteError(c, http.StatusBadRequest, "invalid_slot", err.Error(), nil)
	case errors.Is(err, ErrForbidden):
		httpx.WriteError(c, http.StatusForbidden, "forbidden", "Access denied", nil)
	case errors.Is(err, ErrNotFound):
		httpx.WriteError(c, http.StatusNotFound, "not_found", "Appointment not found", nil)
	default:
		httpx.WriteError(c, http.StatusInternalServerError, "internal_error", "An unexpected error occurred", nil)
	}
}

func mapAppointment(a Appointment) httpx.Appointment {
	return httpx.Appointment{
		Id:             a.ID,
		ClientId:       a.ClientID,
		PractitionerId: a.PractitionerID,
		StartsAt:       a.StartsAt,
		EndsAt:         a.EndsAt,
		Modality:       a.Modality,
		Status:         a.Status,
	}
}
