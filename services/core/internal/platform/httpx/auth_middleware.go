package httpx

import (
	"context"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/authz"
)

const (
	SessionCookieName = "mw_session"
	CSRFCookieName    = "mw_csrf"
	CSRFHeaderName    = "X-CSRF-Token"

	ctxActorKey     = "mw_actor"
	ctxSessionIDKey = "mw_session_id"
	ctxTokenKey     = "mw_session_token"
)

// SessionPrincipal represents the authenticated session resolved by SessionAuthenticator.
type SessionPrincipal struct {
	SessionID uuid.UUID
	Actor     authz.Actor
}

// SessionAuthenticator validates an opaque session token and returns the active principal.
type SessionAuthenticator interface {
	Authenticate(ctx context.Context, rawToken string) (SessionPrincipal, error)
}

// ExtractSessionToken reads the opaque session token from Authorization: Bearer or mw_session cookie.
func ExtractSessionToken(c *gin.Context) (token string, fromCookie bool) {
	authHeader := strings.TrimSpace(c.GetHeader("Authorization"))
	if strings.HasPrefix(authHeader, "Bearer ") {
		return strings.TrimSpace(strings.TrimPrefix(authHeader, "Bearer ")), false
	}
	if cookieVal, err := c.Cookie(SessionCookieName); err == nil && strings.TrimSpace(cookieVal) != "" {
		return strings.TrimSpace(cookieVal), true
	}
	return "", false
}

// RequireSession validates the session token and attaches Actor and SessionID to the Gin context.
func RequireSession(auth SessionAuthenticator) gin.HandlerFunc {
	return func(c *gin.Context) {
		token, fromCookie := ExtractSessionToken(c)
		if token == "" {
			WriteError(c, http.StatusUnauthorized, "unauthorized", "Authentication required", nil)
			return
		}
		if fromCookie && isStateChangingMethod(c.Request.Method) {
			csrfCookie, err := c.Cookie(CSRFCookieName)
			csrfHeader := c.GetHeader(CSRFHeaderName)
			if err != nil || csrfCookie == "" || csrfCookie != csrfHeader {
				WriteError(c, http.StatusForbidden, "csrf_invalid", "Invalid CSRF token", nil)
				return
			}
		}
		principal, err := auth.Authenticate(c.Request.Context(), token)
		if err != nil {
			WriteError(c, http.StatusUnauthorized, "unauthorized", "Invalid or expired session", nil)
			return
		}
		c.Set(ctxActorKey, principal.Actor)
		c.Set(ctxSessionIDKey, principal.SessionID)
		c.Set(ctxTokenKey, token)
		c.Next()
	}
}

// RequireStaffMFA ensures any non-client role has completed MFA verification.
func RequireStaffMFA() gin.HandlerFunc {
	return func(c *gin.Context) {
		actor, ok := ActorFromContext(c)
		if !ok {
			WriteError(c, http.StatusUnauthorized, "unauthorized", "Authentication required", nil)
			return
		}
		if !actor.HasStaffMFA() {
			WriteError(c, http.StatusForbidden, "mfa_required", "Multi-factor authentication is required for this role", nil)
			return
		}
		c.Next()
	}
}

// ActorFromContext retrieves the authenticated authz.Actor from the Gin context.
func ActorFromContext(c *gin.Context) (authz.Actor, bool) {
	val, exists := c.Get(ctxActorKey)
	if !exists {
		return authz.Actor{}, false
	}
	actor, ok := val.(authz.Actor)
	return actor, ok
}

// SessionIDFromContext retrieves the active session ID from the Gin context.
func SessionIDFromContext(c *gin.Context) (uuid.UUID, bool) {
	val, exists := c.Get(ctxSessionIDKey)
	if !exists {
		return uuid.Nil, false
	}
	id, ok := val.(uuid.UUID)
	return id, ok
}

// SessionTokenFromContext retrieves the raw session token from the Gin context.
func SessionTokenFromContext(c *gin.Context) (string, bool) {
	val, exists := c.Get(ctxTokenKey)
	if !exists {
		return "", false
	}
	tok, ok := val.(string)
	return tok, ok
}

func isStateChangingMethod(method string) bool {
	switch method {
	case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
		return true
	default:
		return false
	}
}

var publicPaths = map[string]bool{
	"/v1/health":                      true,
	"/v1/ready":                       true,
	"/v1/auth/signup":                 true,
	"/v1/auth/login":                  true,
	"/v1/auth/otp/send":               true,
	"/v1/auth/otp/verify":             true,
	"/v1/auth/password/reset":         true,
	"/v1/auth/password/reset/confirm": true,
	"/v1/consents/documents":          true,
	"/v1/intake/form":                 true,
	"/v1/help/resources":              true,
	"/v1/practitioners":               true,
	"/v1/practitioners/:id":           true,
	"/v1/plans":                       true,
	"/v1/payhere/notify":              true,
	"/v1/livekit/webhook":             true,
	"/v1/articles":                    true,
	"/v1/articles/:slug":              true,
}

// RouteAuthMiddleware enforces session authentication on protected routes and MFA on /v1/admin/*.
func RouteAuthMiddleware(auth SessionAuthenticator) MiddlewareFunc {
	sessionCheck := RequireSession(auth)
	mfaCheck := RequireStaffMFA()
	return func(c *gin.Context) {
		path := c.FullPath()
		if path == "" {
			path = c.Request.URL.Path
		}
		if publicPaths[path] {
			c.Next()
			return
		}
		if auth == nil {
			WriteError(c, http.StatusUnauthorized, "unauthorized", "Authentication required", nil)
			c.Abort()
			return
		}
		sessionCheck(c)
		if c.IsAborted() {
			return
		}
		if strings.HasPrefix(path, "/v1/admin/") {
			mfaCheck(c)
			if c.IsAborted() {
				return
			}
		}
		c.Next()
	}
}
