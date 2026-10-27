package router

import (
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"
	"github.com/sriniously/go-boilerplate/internal/errs"
	"github.com/sriniously/go-boilerplate/internal/handler"
	"github.com/sriniously/go-boilerplate/internal/middleware"
	"github.com/sriniously/go-boilerplate/internal/server"
)

const (
	apiTitle   = "Go Boilerplate API"
	apiVersion = "1.0.0"
)

func NewRouter(s *server.Server, h *handler.Handlers) http.Handler {
	middlewares := middleware.NewMiddlewares(s)

	huma.NewError = errs.NewHumaError

	mux := http.NewServeMux()
	api := humago.New(mux, apiConfig())

	registerSystemRoutes(api, h)

	mux.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
		errs.WriteJSON(w, errs.NewNotFoundRouteError())
	})

	return chain(
		recordRoute(mux),
		middleware.RequestID(),
		middlewares.RateLimit.Limit(),
		middlewares.Global.CORS(),
		middlewares.Global.Secure(),
		middlewares.Tracing.Trace(),
		middlewares.ContextEnhancer.EnhanceContext(),
		middlewares.Global.RequestLogger(),
		middlewares.Global.Recover(),
	)
}

func apiConfig() huma.Config {
	config := huma.DefaultConfig(apiTitle, apiVersion)
	config.CreateHooks = nil
	config.Components.SecuritySchemes = map[string]*huma.SecurityScheme{
		middleware.BearerSecurityScheme: {
			Type:         "http",
			Scheme:       "bearer",
			BearerFormat: "JWT",
		},
	}
	return config
}

func chain(final http.Handler, middlewares ...func(http.Handler) http.Handler) http.Handler {
	for i := len(middlewares) - 1; i >= 0; i-- {
		final = middlewares[i](final)
	}
	return final
}

func recordRoute(mux *http.ServeMux) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mux.ServeHTTP(w, r)
		middleware.State(r.Context()).Route = r.Pattern
	})
}
