package middleware

import (
	"net/http"
	"runtime/debug"
	"time"

	"github.com/rs/cors"
	"github.com/rs/zerolog"
	"github.com/sriniously/go-boilerplate/internal/errs"
	"github.com/sriniously/go-boilerplate/internal/server"
)

type GlobalMiddlewares struct {
	server *server.Server
}

func NewGlobalMiddlewares(s *server.Server) *GlobalMiddlewares {
	return &GlobalMiddlewares{
		server: s,
	}
}

func (global *GlobalMiddlewares) CORS() func(http.Handler) http.Handler {
	return cors.New(cors.Options{
		AllowedOrigins: global.server.Config.Server.CORSAllowedOrigins,
		AllowedMethods: []string{
			http.MethodGet, http.MethodHead, http.MethodPut,
			http.MethodPatch, http.MethodPost, http.MethodDelete,
		},
		AllowedHeaders: []string{"*"},
		ExposedHeaders: []string{RequestIDHeader},
	}).Handler
}

func (global *GlobalMiddlewares) Secure() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			header := w.Header()
			header.Set("X-XSS-Protection", "1; mode=block")
			header.Set("X-Content-Type-Options", "nosniff")
			header.Set("X-Frame-Options", "SAMEORIGIN")

			next.ServeHTTP(w, r)
		})
	}
}

type statusRecorder struct {
	http.ResponseWriter
	status      int
	wroteHeader bool
}

func (sr *statusRecorder) WriteHeader(status int) {
	if !sr.wroteHeader {
		sr.status = status
		sr.wroteHeader = true
	}
	sr.ResponseWriter.WriteHeader(status)
}

func (sr *statusRecorder) Write(b []byte) (int, error) {
	if !sr.wroteHeader {
		sr.status = http.StatusOK
		sr.wroteHeader = true
	}
	return sr.ResponseWriter.Write(b)
}

func (sr *statusRecorder) Unwrap() http.ResponseWriter {
	return sr.ResponseWriter
}

func (global *GlobalMiddlewares) RequestLogger() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			recorder := &statusRecorder{ResponseWriter: w, status: http.StatusOK}

			next.ServeHTTP(recorder, r)

			state := State(r.Context())
			logger := GetLogger(r.Context())

			var event *zerolog.Event
			switch {
			case recorder.status >= http.StatusInternalServerError:
				event = logger.Error()
			case recorder.status >= http.StatusBadRequest:
				event = logger.Warn()
			default:
				event = logger.Info()
			}

			if state.RequestID != "" {
				event = event.Str("request_id", state.RequestID)
			}

			if state.UserID != "" {
				event = event.Str("user_id", state.UserID)
			}

			event.
				Dur("latency", time.Since(start)).
				Int("status", recorder.status).
				Str("method", r.Method).
				Str("uri", r.RequestURI).
				Str("route", state.Route).
				Str("host", r.Host).
				Str("ip", ClientIP(r)).
				Str("user_agent", r.UserAgent()).
				Msg("API")
		})
	}
}

func (global *GlobalMiddlewares) Recover() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				recovered := recover()
				if recovered == nil {
					return
				}
				if recovered == http.ErrAbortHandler {
					panic(recovered)
				}

				GetLogger(r.Context()).Error().
					Interface("panic", recovered).
					Bytes("stack", debug.Stack()).
					Msg("panic recovered")

				errs.WriteJSON(w, errs.NewInternalServerError())
			}()

			next.ServeHTTP(w, r)
		})
	}
}
