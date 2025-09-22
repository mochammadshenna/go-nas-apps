package controller

import (
	"net/http"
    "strconv"

	"go-nas-apps/internal/model/api"

	"github.com/gin-gonic/gin"
)

// BaseController provides common controller functionality
type BaseController struct{}

// SendSuccessResponse sends a success response
func (bc *BaseController) SendSuccessResponse(c *gin.Context, data interface{}) {
	response := api.NewSuccessResponse(data)
	c.JSON(http.StatusOK, response)
}

// SendCreatedResponse sends a created response
func (bc *BaseController) SendCreatedResponse(c *gin.Context, data interface{}) {
	response := api.NewSuccessResponse(data)
	c.JSON(http.StatusCreated, response)
}

// SendErrorResponse sends an error response
func (bc *BaseController) SendErrorResponse(c *gin.Context, statusCode int, message string) {
	response := api.NewErrorResponse(message)
	c.JSON(statusCode, response)
}

// SendValidationError sends a validation error response
func (bc *BaseController) SendValidationError(c *gin.Context, message string) {
	bc.SendErrorResponse(c, http.StatusBadRequest, message)
}

// SendUnauthorizedError sends an unauthorized error response
func (bc *BaseController) SendUnauthorizedError(c *gin.Context, message string) {
	bc.SendErrorResponse(c, http.StatusUnauthorized, message)
}

// SendNotFoundError sends a not found error response
func (bc *BaseController) SendNotFoundError(c *gin.Context, message string) {
	bc.SendErrorResponse(c, http.StatusNotFound, message)
}

// SendInternalServerError sends an internal server error response
func (bc *BaseController) SendInternalServerError(c *gin.Context, message string) {
	bc.SendErrorResponse(c, http.StatusInternalServerError, message)
}

// parseInt is a shared helper for controllers
func parseInt(s string, def int) int {
    if s == "" {
        return def
    }
    if v, err := strconv.Atoi(s); err == nil {
        return v
    }
    return def
}
