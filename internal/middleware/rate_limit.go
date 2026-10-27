package middleware

import (
	"net/http"
	"sync"
	"time"

	"github.com/sriniously/go-boilerplate/internal/errs"
	"github.com/sriniously/go-boilerplate/internal/server"
	"golang.org/x/time/rate"
)

const (
	requestsPerSecond = 20
	visitorTTL        = 3 * time.Minute
	cleanupInterval   = time.Minute
)

type visitor struct {
	limiter  *rate.Limiter
	lastSeen time.Time
}

type RateLimitMiddleware struct {
	server      *server.Server
	mu          sync.Mutex
	visitors    map[string]*visitor
	lastCleanup time.Time
}

func NewRateLimitMiddleware(s *server.Server) *RateLimitMiddleware {
	return &RateLimitMiddleware{
		server:      s,
		visitors:    make(map[string]*visitor),
		lastCleanup: time.Now(),
	}
}

func (rl *RateLimitMiddleware) allow(identifier string) bool {
	now := time.Now()

	rl.mu.Lock()
	defer rl.mu.Unlock()

	if now.Sub(rl.lastCleanup) > cleanupInterval {
		for key, v := range rl.visitors {
			if now.Sub(v.lastSeen) > visitorTTL {
				delete(rl.visitors, key)
			}
		}
		rl.lastCleanup = now
	}

	v, ok := rl.visitors[identifier]
	if !ok {
		v = &visitor{limiter: rate.NewLimiter(rate.Limit(requestsPerSecond), requestsPerSecond)}
		rl.visitors[identifier] = v
	}
	v.lastSeen = now

	return v.limiter.Allow()
}

func (rl *RateLimitMiddleware) Limit() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ip := ClientIP(r)
			if rl.allow(ip) {
				next.ServeHTTP(w, r)
				return
			}

			rl.recordHit(r.URL.Path)

			rl.server.Logger.Warn().
				Str("request_id", GetRequestID(r.Context())).
				Str("identifier", ip).
				Str("path", r.URL.Path).
				Str("method", r.Method).
				Str("ip", ip).
				Msg("rate limit exceeded")

			errs.WriteJSON(w, errs.NewTooManyRequestsError("Rate limit exceeded"))
		})
	}
}

func (rl *RateLimitMiddleware) recordHit(endpoint string) {
	if rl.server.LoggerService != nil && rl.server.LoggerService.GetApplication() != nil {
		rl.server.LoggerService.GetApplication().RecordCustomEvent("RateLimitHit", map[string]interface{}{
			"endpoint": endpoint,
		})
	}
}
