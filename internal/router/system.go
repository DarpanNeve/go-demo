package router

import (
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/sriniously/go-boilerplate/internal/handler"
)

func registerSystemRoutes(api huma.API, h *handler.Handlers) {
	handler.Register(api, huma.Operation{
		OperationID: "health-check",
		Method:      http.MethodGet,
		Path:        "/status",
		Summary:     "Service health",
		Description: "Reports database and Redis connectivity.",
		Tags:        []string{"system"},
		Errors:      []int{http.StatusServiceUnavailable},
	}, h.Health.CheckHealth)
}
