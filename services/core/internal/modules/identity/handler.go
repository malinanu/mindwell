package identity

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/authz"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/httpx"
)

// Handler exposes identity HTTP handlers.
type Handler struct {
	svc           *Service
	secureCookies bool
}

// NewHandler creates an identity Handler.
func NewHandler(svc *Service, secureCookies bool) *Handler {
	return &Handler{svc: svc, secureCookies: secureCookies}
}

func (h *Handler) PostAuthSignup(c *gin.Context) {
	var req httpx.SignupRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.WriteError(c, http.StatusBadRequest, "invalid_request", "Invalid request body", nil)
		return
	}
	var email, phone string
	if req.Email != nil {
		email = string(*req.Email)
	}
	if req.Phone != nil {
		phone = *req.Phone
	}
	res, err := h.svc.Signup(c.Request.Context(), SignupInput{
		Email:    email,
		Phone:    phone,
		Password: req.Password,
		DOBYear:  req.DobYear,
		Locale:   string(req.Locale),
		Device:   c.GetHeader("User-Agent"),
		IPHash:   hashIP(c.ClientIP()),
	})
	if err != nil {
		h.writeIdentityError(c, err)
		return
	}
	h.setSessionCookies(c, res.Token)
	c.JSON(http.StatusCreated, mapAuthResponse(res))
}

func (h *Handler) PostAuthLogin(c *gin.Context) {
	var req httpx.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.WriteError(c, http.StatusBadRequest, "invalid_request", "Invalid request body", nil)
		return
	}
	res, err := h.svc.Login(c.Request.Context(), req.Identifier, req.Password, c.GetHeader("User-Agent"), hashIP(c.ClientIP()))
	if err != nil {
		h.writeIdentityError(c, err)
		return
	}
	h.setSessionCookies(c, res.Token)
	c.JSON(http.StatusOK, mapAuthResponse(res))
}

func (h *Handler) PostAuthOtpSend(c *gin.Context) {
	var req httpx.OTPSendRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.WriteError(c, http.StatusBadRequest, "invalid_request", "Invalid request body", nil)
		return
	}
	if err := h.svc.SendOTP(c.Request.Context(), req.Phone, string(req.Purpose)); err != nil {
		h.writeIdentityError(c, err)
		return
	}
	c.JSON(http.StatusAccepted, httpx.StatusResponse{Status: "queued"})
}

func (h *Handler) PostAuthOtpVerify(c *gin.Context) {
	var req httpx.OTPVerifyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.WriteError(c, http.StatusBadRequest, "invalid_request", "Invalid request body", nil)
		return
	}
	res, err := h.svc.VerifyOTP(c.Request.Context(), req.Phone, req.Code, string(req.Purpose), c.GetHeader("User-Agent"), hashIP(c.ClientIP()))
	if err != nil {
		h.writeIdentityError(c, err)
		return
	}
	h.setSessionCookies(c, res.Token)
	c.JSON(http.StatusOK, mapAuthResponse(res))
}

func (h *Handler) PostAuthMfaTotpEnroll(c *gin.Context) {
	actor, ok := httpx.ActorFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusUnauthorized, "unauthorized", "Authentication required", nil)
		return
	}
	enrollment, err := h.svc.EnrollTOTP(c.Request.Context(), actor.UserID)
	if err != nil {
		h.writeIdentityError(c, err)
		return
	}
	c.JSON(http.StatusOK, httpx.TOTPEnrollResponse{
		Secret:        enrollment.Secret,
		OtpauthUri:    enrollment.OTPAuthURI,
		RecoveryCodes: enrollment.RecoveryCodes,
	})
}

func (h *Handler) PostAuthMfaTotpVerify(c *gin.Context) {
	actor, ok := httpx.ActorFromContext(c)
	sessionID, okSess := httpx.SessionIDFromContext(c)
	rawToken, _ := httpx.SessionTokenFromContext(c)
	if !ok || !okSess {
		httpx.WriteError(c, http.StatusUnauthorized, "unauthorized", "Authentication required", nil)
		return
	}
	var req httpx.TOTPVerifyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.WriteError(c, http.StatusBadRequest, "invalid_request", "Invalid request body", nil)
		return
	}
	res, err := h.svc.VerifyTOTP(c.Request.Context(), actor.UserID, sessionID, rawToken, req.Code, hashIP(c.ClientIP()))
	if err != nil {
		h.writeIdentityError(c, err)
		return
	}
	c.JSON(http.StatusOK, mapAuthResponse(res))
}

func (h *Handler) PostAuthPasswordReset(c *gin.Context) {
	var req httpx.PasswordResetRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.WriteError(c, http.StatusBadRequest, "invalid_request", "Invalid request body", nil)
		return
	}
	_ = h.svc.RequestPasswordReset(c.Request.Context(), req.Identifier, string(req.Channel))
	c.JSON(http.StatusAccepted, httpx.StatusResponse{Status: "queued"})
}

func (h *Handler) PostAuthPasswordResetConfirm(c *gin.Context) {
	var req httpx.PasswordResetConfirmRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.WriteError(c, http.StatusBadRequest, "invalid_request", "Invalid request body", nil)
		return
	}
	if err := h.svc.ConfirmPasswordReset(c.Request.Context(), req.Token, req.NewPassword, hashIP(c.ClientIP())); err != nil {
		h.writeIdentityError(c, err)
		return
	}
	c.JSON(http.StatusOK, httpx.StatusResponse{Status: "ok"})
}

func (h *Handler) PostAuthLogout(c *gin.Context) {
	actor, ok := httpx.ActorFromContext(c)
	sessionID, okSess := httpx.SessionIDFromContext(c)
	rawToken, _ := httpx.SessionTokenFromContext(c)
	if ok && okSess {
		_ = h.svc.Logout(c.Request.Context(), actor.UserID, sessionID, rawToken)
	}
	h.clearSessionCookies(c)
	c.JSON(http.StatusOK, httpx.StatusResponse{Status: "ok"})
}

func (h *Handler) PostAuthLogoutAll(c *gin.Context) {
	actor, ok := httpx.ActorFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusUnauthorized, "unauthorized", "Authentication required", nil)
		return
	}
	if err := h.svc.LogoutAll(c.Request.Context(), actor.UserID); err != nil {
		h.writeIdentityError(c, err)
		return
	}
	h.clearSessionCookies(c)
	c.JSON(http.StatusOK, httpx.StatusResponse{Status: "ok"})
}

func (h *Handler) GetMe(c *gin.Context) {
	actor, ok := httpx.ActorFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusUnauthorized, "unauthorized", "Authentication required", nil)
		return
	}
	profile, err := h.svc.GetProfile(c.Request.Context(), actor.UserID, actor.ActiveRole)
	if err != nil {
		h.writeIdentityError(c, err)
		return
	}
	c.JSON(http.StatusOK, mapProfile(profile))
}

func (h *Handler) PatchMe(c *gin.Context) {
	actor, ok := httpx.ActorFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusUnauthorized, "unauthorized", "Authentication required", nil)
		return
	}
	var req httpx.UpdateMeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.WriteError(c, http.StatusBadRequest, "invalid_request", "Invalid request body", nil)
		return
	}
	profile, err := h.svc.UpdateLocale(c.Request.Context(), actor.UserID, actor.ActiveRole, string(req.Locale))
	if err != nil {
		h.writeIdentityError(c, err)
		return
	}
	c.JSON(http.StatusOK, mapProfile(profile))
}

func (h *Handler) PostMeRole(c *gin.Context) {
	actor, ok := httpx.ActorFromContext(c)
	sessionID, okSess := httpx.SessionIDFromContext(c)
	rawToken, _ := httpx.SessionTokenFromContext(c)
	if !ok || !okSess {
		httpx.WriteError(c, http.StatusUnauthorized, "unauthorized", "Authentication required", nil)
		return
	}
	var req httpx.SwitchRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.WriteError(c, http.StatusBadRequest, "invalid_request", "Invalid request body", nil)
		return
	}
	profile, err := h.svc.SwitchRole(c.Request.Context(), actor, sessionID, rawToken, authz.Role(req.Role), hashIP(c.ClientIP()))
	if err != nil {
		h.writeIdentityError(c, err)
		return
	}
	c.JSON(http.StatusOK, mapProfile(profile))
}

func (h *Handler) GetMeSessions(c *gin.Context) {
	actor, ok := httpx.ActorFromContext(c)
	currentSessID, _ := httpx.SessionIDFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusUnauthorized, "unauthorized", "Authentication required", nil)
		return
	}
	sessions, err := h.svc.ListSessions(c.Request.Context(), actor.UserID)
	if err != nil {
		h.writeIdentityError(c, err)
		return
	}
	out := make([]httpx.SessionInfo, 0, len(sessions))
	for _, s := range sessions {
		out = append(out, httpx.SessionInfo{
			Id:         s.ID,
			ActiveRole: string(s.ActiveRole),
			Device:     s.Device,
			CreatedAt:  s.CreatedAt,
			ExpiresAt:  s.ExpiresAt,
			Current:    s.ID == currentSessID,
		})
	}
	c.JSON(http.StatusOK, httpx.SessionListResponse{Sessions: out})
}

func (h *Handler) DeleteMeSession(c *gin.Context, id uuid.UUID) {
	actor, ok := httpx.ActorFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusUnauthorized, "unauthorized", "Authentication required", nil)
		return
	}
	if err := h.svc.Logout(c.Request.Context(), actor.UserID, id, ""); err != nil {
		h.writeIdentityError(c, err)
		return
	}
	c.JSON(http.StatusOK, httpx.StatusResponse{Status: "ok"})
}

func (h *Handler) setSessionCookies(c *gin.Context, rawToken string) {
	if rawToken == "" {
		return
	}
	csrf, _ := generateOpaqueToken(16)
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(httpx.SessionCookieName, rawToken, 7*24*3600, "/", "", h.secureCookies, true)
	c.SetCookie(httpx.CSRFCookieName, csrf, 7*24*3600, "/", "", h.secureCookies, false)
}

func (h *Handler) clearSessionCookies(c *gin.Context) {
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(httpx.SessionCookieName, "", -1, "/", "", h.secureCookies, true)
	c.SetCookie(httpx.CSRFCookieName, "", -1, "/", "", h.secureCookies, false)
}

func (h *Handler) writeIdentityError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, ErrUnderAge):
		httpx.WriteError(c, http.StatusBadRequest, "under_age", err.Error(), strPtr("dob_year"))
	case errors.Is(err, ErrPasswordTooShort):
		httpx.WriteError(c, http.StatusBadRequest, "weak_password", err.Error(), strPtr("password"))
	case errors.Is(err, ErrPasswordBreached):
		httpx.WriteError(c, http.StatusBadRequest, "breached_password", err.Error(), strPtr("password"))
	case errors.Is(err, ErrInvalidInput), errors.Is(err, ErrInvalidResetToken):
		httpx.WriteError(c, http.StatusBadRequest, "invalid_request", err.Error(), nil)
	case errors.Is(err, ErrConflict):
		httpx.WriteError(c, http.StatusConflict, "conflict", "An account with this contact already exists", nil)
	case errors.Is(err, ErrAccountLocked):
		httpx.WriteError(c, http.StatusLocked, "account_locked", "Account temporarily locked due to failed attempts", nil)
	case errors.Is(err, ErrAccountSuspended):
		httpx.WriteError(c, http.StatusForbidden, "account_suspended", "Account is suspended", nil)
	case errors.Is(err, ErrOTPRateLimited):
		httpx.WriteError(c, http.StatusTooManyRequests, "rate_limited", "Too many OTP requests", nil)
	case errors.Is(err, ErrMFARequired), errors.Is(err, ErrRoleNotAssigned):
		httpx.WriteError(c, http.StatusForbidden, "forbidden", err.Error(), nil)
	case errors.Is(err, ErrInvalidCredentials), errors.Is(err, ErrInvalidOTP):
		httpx.WriteError(c, http.StatusUnauthorized, "unauthorized", "Invalid credentials", nil)
	default:
		httpx.WriteError(c, http.StatusInternalServerError, "internal_error", "An unexpected error occurred", nil)
	}
}

func mapAuthResponse(res AuthResult) httpx.AuthResponse {
	var tok *string
	if res.Token != "" {
		t := res.Token
		tok = &t
	}
	return httpx.AuthResponse{
		Token:       tok,
		MfaRequired: res.MFARequired,
		User:        mapProfile(res.User),
	}
}

func mapProfile(p Profile) httpx.UserProfile {
	roles := make([]string, 0, len(p.Roles))
	for _, r := range p.Roles {
		roles = append(roles, string(r))
	}
	return httpx.UserProfile{
		Id:         p.ID,
		Locale:     httpx.UserProfileLocale(p.Locale),
		Status:     p.Status,
		ActiveRole: string(p.ActiveRole),
		Roles:      roles,
		MfaEnabled: p.MFAEnabled,
	}
}

func hashIP(ip string) string {
	if ip == "" {
		return ""
	}
	sum := sha256.Sum256([]byte(ip))
	return hex.EncodeToString(sum[:])
}

func strPtr(s string) *string { return &s }
