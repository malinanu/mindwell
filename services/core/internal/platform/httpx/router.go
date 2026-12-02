package httpx

import (
	"log/slog"
	"time"

	"github.com/gin-gonic/gin"
)

// RouterOptions configures the base Gin router.
type RouterOptions struct {
	Logger         *slog.Logger
	RateLimitStore RateLimitStore
	RateLimitMax   int
	RateLimitWin   time.Duration
	ReleaseMode    bool
}

// NewRouter creates a Gin engine with request ID, security headers, access logging, recovery, and rate limiting.
func NewRouter(opts RouterOptions) *gin.Engine {
	if opts.ReleaseMode {
		gin.SetMode(gin.ReleaseMode)
	} else {
		gin.SetMode(gin.TestMode)
	}

	r := gin.New()
	r.Use(RequestID())
	r.Use(SecurityHeaders())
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
	return r
}
