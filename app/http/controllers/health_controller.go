package controllers

import (
	"context"

	"github.com/goravel/framework/contracts/http"
)

type HealthChecker interface {
	Check(context.Context) error
}

type HealthController struct {
	health HealthChecker
}

func NewHealthController(health HealthChecker) *HealthController {
	return &HealthController{health: health}
}

func (r *HealthController) Show(ctx http.Context) http.Response {
	if err := r.health.Check(ctx.Context()); err != nil {
		return ctx.Response().Json(http.StatusServiceUnavailable, map[string]any{
			"status":   "unhealthy",
			"database": "error",
		})
	}

	return ctx.Response().Json(http.StatusOK, map[string]any{
		"status":   "ok",
		"database": "ok",
	})
}
