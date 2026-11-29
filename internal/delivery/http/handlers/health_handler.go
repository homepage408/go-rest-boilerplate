package handlers

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/homepage408/go-rest-boilerplate/config"
	response "github.com/homepage408/go-rest-boilerplate/internal/delivery/http/dto/response"
	"github.com/jackc/pgx/v5/pgxpool"
)

type HealthHandler struct {
	cfg config.Config
	db  *pgxpool.Pool
}

type AppInfo struct {
	Name   string `json:"name"`
	Status string `json:"status"`
}

type HealthStatus struct {
	Status   string            `json:"status"`
	Services map[string]string `json:"services"`
}

func NewHealthHandler(cfg config.Config, db *pgxpool.Pool) *HealthHandler {
	return &HealthHandler{
		cfg: cfg,
		db:  db,
	}
}

func (h *HealthHandler) Root(c *gin.Context) {
	c.JSON(http.StatusOK, response.SuccessResponse[AppInfo]{
		Success: true,
		Message: "Welcome to " + h.cfg.Server.AppName,
		Data: AppInfo{
			Name:   h.cfg.Server.AppName,
			Status: "running",
		},
	})
}

func (h *HealthHandler) Health(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
	defer cancel()

	services := make(map[string]string, 1)
	healthy := true

	if err := h.db.Ping(ctx); err != nil {
		services["postgres"] = "down"
		healthy = false
	} else {
		services["postgres"] = "up"
	}

	if !healthy {
		c.JSON(http.StatusServiceUnavailable, response.ErrorResponse{
			Success: false,
			Message: "Service unavailable",
			Errors: HealthStatus{
				Status:   "degraded",
				Services: services,
			},
		})
		return
	}

	c.JSON(http.StatusOK, response.SuccessResponse[HealthStatus]{
		Success: true,
		Message: "Service is healthy",
		Data: HealthStatus{
			Status:   "ok",
			Services: services,
		},
	})
}
