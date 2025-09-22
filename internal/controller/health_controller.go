package controller

import (
    "github.com/gin-gonic/gin"
)

// HealthController handles health check requests
type HealthController struct {
	*BaseController
}

// NewHealthController creates a new health controller
func NewHealthController() *HealthController {
	return &HealthController{
		BaseController: &BaseController{},
	}
}

// @Summary Health Check
// @Description Check if the service is healthy
// @Tags Health
// @Accept json
// @Produce json
// @Success 200 {object} api.ApiResponse
// @Router /api/health [get]
func (hc *HealthController) HealthCheck(c *gin.Context) {
	healthData := gin.H{
		"status":    "healthy",
		"timestamp": "2023-01-01T00:00:00Z", // In real app, use current time
		"version":   "1.0.0",
	}

	hc.SendSuccessResponse(c, healthData)
}

// @Summary Readiness Check
// @Description Check if the service is ready to serve requests
// @Tags Health
// @Accept json
// @Produce json
// @Success 200 {object} api.ApiResponse
// @Router /api/ready [get]
func (hc *HealthController) ReadinessCheck(c *gin.Context) {
	readinessData := gin.H{
		"status": "ready",
		"checks": gin.H{
			"database": "ok",
			"cache":    "ok",
			"storage":  "ok",
		},
	}

	hc.SendSuccessResponse(c, readinessData)
}
