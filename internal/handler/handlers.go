package handler

import (
	"github.com/sriniously/go-boilerplate/internal/server"
	"github.com/sriniously/go-boilerplate/internal/service"
)

type Handlers struct {
	Health *HealthHandler
}

func NewHandlers(s *server.Server, services *service.Services) *Handlers {
	return &Handlers{
		Health: NewHealthHandler(s),
	}
}
