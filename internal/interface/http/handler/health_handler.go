package handler

import (
	"net/http"

	"eastwater-backend/internal/core/common"
	"eastwater-backend/internal/core/port"
	"github.com/gin-gonic/gin"
)

// HealthHandler provides readiness and liveness health checks
type HealthHandler struct {
	hikPort port.HikCentralPort
}

// NewHealthHandler creates a new instance of HealthHandler
func NewHealthHandler(hikPort port.HikCentralPort) *HealthHandler {
	return &HealthHandler{
		hikPort: hikPort,
	}
}

// HealthCheck responds with current application status and HikCentral probe
// @Summary Health Check
// @Description Checks service health and outbound HikCentral connectivity
// @Tags System
// @Produce json
// @Success 200 {object} common.APIResponse "Service Healthy"
// @Router /health [get]
func (h *HealthHandler) HealthCheck(c *gin.Context) {
	hikStatus := "connected"
	if err := h.hikPort.CheckHealth(c.Request.Context()); err != nil {
		hikStatus = "unreachable"
	}

	common.SuccessResponse(c, "Service is healthy", gin.H{
		"status":     "ok",
		"database":   "none (stateless proxy)",
		"hikcentral": hikStatus,
	})
}

// Ping provides a simple ping endpoint
// @Summary Ping
// @Description Simple liveness ping endpoint
// @Tags System
// @Produce json
// @Success 200 {object} map[string]string "pong"
// @Router /ping [get]
func (h *HealthHandler) Ping(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"message": "pong",
	})
}
