package middleware

import (
	"net/http"

	"github.com/newrelic/go-agent/v3/newrelic"
	"github.com/sriniously/go-boilerplate/internal/logger"
	"github.com/sriniously/go-boilerplate/internal/server"
)

type ContextEnhancer struct {
	server *server.Server
}

func NewContextEnhancer(s *server.Server) *ContextEnhancer {
	return &ContextEnhancer{server: s}
}

func (ce *ContextEnhancer) EnhanceContext() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			state := State(r.Context())

			contextLogger := ce.server.Logger.With().
				Str("request_id", state.RequestID).
				Str("method", r.Method).
				Str("path", r.URL.Path).
				Str("ip", ClientIP(r)).
				Logger()

			if txn := newrelic.FromContext(r.Context()); txn != nil {
				contextLogger = logger.WithTraceContext(contextLogger, txn)
			}

			state.Logger = &contextLogger

			next.ServeHTTP(w, r)
		})
	}
}
