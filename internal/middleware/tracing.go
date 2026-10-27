package middleware

import (
	"net/http"

	"github.com/newrelic/go-agent/v3/newrelic"
	"github.com/sriniously/go-boilerplate/internal/server"
)

const unmatchedRoute = "unmatched"

type TracingMiddleware struct {
	server *server.Server
	nrApp  *newrelic.Application
}

func NewTracingMiddleware(s *server.Server, nrApp *newrelic.Application) *TracingMiddleware {
	return &TracingMiddleware{
		server: s,
		nrApp:  nrApp,
	}
}

func (tm *TracingMiddleware) Trace() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		if tm.nrApp == nil {
			return next
		}

		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			txn := tm.nrApp.StartTransaction(r.Method + " " + unmatchedRoute)
			defer txn.End()

			txn.SetWebRequestHTTP(r)
			w = txn.SetWebResponse(w)
			r = newrelic.RequestWithTransactionContext(r, txn)

			state := State(r.Context())
			txn.AddAttribute("http.real_ip", ClientIP(r))
			txn.AddAttribute("http.user_agent", r.UserAgent())
			if state.RequestID != "" {
				txn.AddAttribute("request.id", state.RequestID)
			}

			next.ServeHTTP(w, r)

			if state.Route != "" {
				txn.SetName(state.Route)
			}
			if state.UserID != "" {
				txn.AddAttribute("user.id", state.UserID)
			}
		})
	}
}
