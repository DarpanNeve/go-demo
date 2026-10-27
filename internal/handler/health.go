package handler

import (
	"context"
	"net/http"
	"time"

	"github.com/rs/zerolog"
	"github.com/sriniously/go-boilerplate/internal/middleware"
	"github.com/sriniously/go-boilerplate/internal/server"
)

const healthCheckTimeout = 5 * time.Second

type HealthHandler struct {
	Handler
}

func NewHealthHandler(s *server.Server) *HealthHandler {
	return &HealthHandler{
		Handler: NewHandler(s),
	}
}

type HealthCheck struct {
	Status       string `json:"status" enum:"healthy,unhealthy"`
	ResponseTime string `json:"response_time"`
}

type HealthBody struct {
	Status      string                 `json:"status" enum:"healthy,unhealthy"`
	Timestamp   time.Time              `json:"timestamp"`
	Environment string                 `json:"environment"`
	Checks      map[string]HealthCheck `json:"checks"`
}

type HealthOutput struct {
	Status int
	Body   HealthBody
}

func (h *HealthHandler) CheckHealth(ctx context.Context, _ *struct{}) (*HealthOutput, error) {
	start := time.Now()
	logger := middleware.GetLogger(ctx).With().Str("operation", "health_check").Logger()

	body := HealthBody{
		Status:      "healthy",
		Timestamp:   time.Now().UTC(),
		Environment: h.server.Config.Primary.Env,
		Checks:      make(map[string]HealthCheck),
	}

	h.runCheck(ctx, &logger, &body, "database", h.server.DB.Pool.Ping)
	if h.server.Redis != nil {
		h.runCheck(ctx, &logger, &body, "redis", func(ctx context.Context) error {
			return h.server.Redis.Ping(ctx).Err()
		})
	}

	if body.Status == "unhealthy" {
		logger.Warn().Dur("total_duration", time.Since(start)).Msg("health check failed")
		h.recordEvent(map[string]interface{}{
			"check_type":        "overall",
			"operation":         "health_check",
			"error_type":        "overall_unhealthy",
			"total_duration_ms": time.Since(start).Milliseconds(),
		})
		return &HealthOutput{Status: http.StatusServiceUnavailable, Body: body}, nil
	}

	logger.Info().Dur("total_duration", time.Since(start)).Msg("health check passed")

	return &HealthOutput{Status: http.StatusOK, Body: body}, nil
}

func (h *HealthHandler) runCheck(
	ctx context.Context,
	logger *zerolog.Logger,
	body *HealthBody,
	name string,
	ping func(context.Context) error,
) {
	checkCtx, cancel := context.WithTimeout(ctx, healthCheckTimeout)
	defer cancel()

	start := time.Now()
	err := ping(checkCtx)
	elapsed := time.Since(start)

	if err != nil {
		body.Status = "unhealthy"
		body.Checks[name] = HealthCheck{Status: "unhealthy", ResponseTime: elapsed.String()}
		logger.Error().Err(err).Dur("response_time", elapsed).Msgf("%s health check failed", name)
		h.recordEvent(map[string]interface{}{
			"check_type":       name,
			"operation":        "health_check",
			"error_type":       name + "_unhealthy",
			"response_time_ms": elapsed.Milliseconds(),
			"error_message":    err.Error(),
		})
		return
	}

	body.Checks[name] = HealthCheck{Status: "healthy", ResponseTime: elapsed.String()}
	logger.Info().Dur("response_time", elapsed).Msgf("%s health check passed", name)
}

func (h *HealthHandler) recordEvent(attributes map[string]interface{}) {
	if h.server.LoggerService != nil && h.server.LoggerService.GetApplication() != nil {
		h.server.LoggerService.GetApplication().RecordCustomEvent("HealthCheckError", attributes)
	}
}
