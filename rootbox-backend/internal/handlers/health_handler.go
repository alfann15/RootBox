package handlers

import (
	"context"
	"time"

	"github.com/alfanzaid/rootbox-backend/internal/database"
	"github.com/alfanzaid/rootbox-backend/internal/utils"
	"github.com/gofiber/fiber/v2"
)

// HealthHandler menyediakan endpoint health check.
type HealthHandler struct {
	db        *database.DB
	startedAt time.Time
	version   string
}

// NewHealthHandler membuat HealthHandler baru.
func NewHealthHandler(db *database.DB, version string) *HealthHandler {
	return &HealthHandler{
		db:        db,
		startedAt: time.Now(),
		version:   version,
	}
}

// Check adalah handler untuk GET /health.
// Mengecek koneksi database dan return status.
func (h *HealthHandler) Check(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(c.Context(), 2*time.Second)
	defer cancel()

	dbStatus := "ok"
	dbHealthy := true
	if err := h.db.Ping(ctx); err != nil {
		dbStatus = "error: " + err.Error()
		dbHealthy = false
	}

	status := "ok"
	httpStatus := fiber.StatusOK
	if !dbHealthy {
		status = "degraded"
		httpStatus = fiber.StatusServiceUnavailable
	}

	return c.Status(httpStatus).JSON(utils.APIResponse{
		Success: dbHealthy,
		Data: fiber.Map{
			"status":    status,
			"version":   h.version,
			"uptime":    time.Since(h.startedAt).String(),
			"timestamp": time.Now().UTC().Format(time.RFC3339),
			"services": fiber.Map{
				"database": dbStatus,
			},
		},
	})
}

// Ping endpoint sederhana yang return pong (tidak cek dependencies).
func (h *HealthHandler) Ping(c *fiber.Ctx) error {
	return utils.Success(c, "pong", nil)
}
