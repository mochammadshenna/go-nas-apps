package controller

import (
    "go-nas-apps/internal/service"

    "github.com/gin-gonic/gin"
)

// SystemController handles system-related HTTP requests
type SystemController struct {
	*BaseController
	systemService service.SystemService
}

// NewSystemController creates a new system controller
func NewSystemController(systemService service.SystemService) *SystemController {
	return &SystemController{
		BaseController: &BaseController{},
		systemService:  systemService,
	}
}

// @Summary Get System Stats
// @Description Get current system statistics
// @Tags System
// @Accept json
// @Produce json
// @Success 200 {object} api.ApiResponse{data=entity.SystemStats}
// @Router /api/system/stats [get]
// @Security BearerAuth
func (sc *SystemController) GetSystemStats(c *gin.Context) {
	stats, err := sc.systemService.GetCurrentStats(c.Request.Context())
	if err != nil {
		sc.SendInternalServerError(c, "Failed to get system stats")
		return
	}

	sc.SendSuccessResponse(c, stats)
}

// @Summary Get System Stats History
// @Description Get system statistics history
// @Tags System
// @Accept json
// @Produce json
// @Param limit query int false "Limit" default(10)
// @Success 200 {object} api.ApiResponse{data=[]entity.SystemStats}
// @Router /api/system/stats/history [get]
// @Security BearerAuth
func (sc *SystemController) GetSystemStatsHistory(c *gin.Context) {
    limit := parseInt(c.Query("limit"), 10)

	stats, err := sc.systemService.GetStatsHistory(c.Request.Context(), limit)
	if err != nil {
		sc.SendInternalServerError(c, "Failed to get system stats history")
		return
	}

	sc.SendSuccessResponse(c, stats)
}

