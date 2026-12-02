package httpx

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// RouterOptions configures the base Gin router.
type RouterOptions struct {
	Logger             *slog.Logger
	RateLimitStore     RateLimitStore
	RateLimitMax       int
	RateLimitWin       time.Duration
	ReleaseMode        bool
	CORSAllowedOrigins []string
}

// NewRouter creates a Gin engine with request ID, security headers, CORS, access logging, recovery, and rate limiting.
func NewRouter(opts RouterOptions) *gin.Engine {
	if opts.ReleaseMode {
		gin.SetMode(gin.ReleaseMode)
	} else {
		gin.SetMode(gin.TestMode)
	}

	r := gin.New()
	r.Use(RequestID())
	r.Use(SecurityHeaders())
	r.Use(CORS(opts.CORSAllowedOrigins))
	if opts.Logger != nil {
		r.Use(Recovery(opts.Logger))
		r.Use(AccessLog(opts.Logger))
	} else {
		r.Use(gin.Recovery())
	}
	if opts.RateLimitStore != nil && opts.RateLimitMax > 0 {
		win := opts.RateLimitWin
		if win <= 0 {
			win = time.Minute
		}
		r.Use(RateLimit(opts.RateLimitStore, opts.RateLimitMax, win, opts.Logger))
	}
	r.NoRoute(func(c *gin.Context) {
		if c.Request.Method == http.MethodOptions {
			c.Status(http.StatusNoContent)
			return
		}
		WriteError(c, http.StatusNotFound, "not_found", "Route not found", nil)
	})
	return r
}
