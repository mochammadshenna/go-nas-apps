package controller

import (
    "go-nas-apps/internal/model/api"
    "go-nas-apps/internal/service"

    "github.com/gin-gonic/gin"
)

// UserController handles user-related HTTP requests
type UserController struct {
	*BaseController
	userService service.UserService
}

// NewUserController creates a new user controller
func NewUserController(userService service.UserService) *UserController {
	return &UserController{
		BaseController: &BaseController{},
		userService:    userService,
	}
}

// @Summary Create User
// @Description Create a new user account
// @Tags User
// @Accept json
// @Produce json
// @Param request body api.CreateUserRequest true "User creation request"
// @Success 201 {object} api.ApiResponse{data=entity.User}
// @Failure 400 {object} api.ApiResponse
// @Failure 500 {object} api.ApiResponse
// @Router /api/users [post]
func (uc *UserController) CreateUser(c *gin.Context) {
	var req api.CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		uc.SendValidationError(c, "Invalid request format")
		return
	}

	user, err := uc.userService.CreateUser(c.Request.Context(), req)
	if err != nil {
		uc.SendInternalServerError(c, "Failed to create user")
		return
	}

	uc.SendCreatedResponse(c, user)
}

// @Summary Login User
// @Description Authenticate user and return JWT token
// @Tags User
// @Accept json
// @Produce json
// @Param request body api.LoginUserRequest true "Login request"
// @Success 200 {object} api.ApiResponse{data=api.LoginResponse}
// @Failure 400 {object} api.ApiResponse
// @Failure 401 {object} api.ApiResponse
// @Router /api/auth/login [post]
func (uc *UserController) LoginUser(c *gin.Context) {
	var req api.LoginUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		uc.SendValidationError(c, "Invalid request format")
		return
	}

	loginResp, err := uc.userService.LoginUser(c.Request.Context(), req)
	if err != nil {
		uc.SendUnauthorizedError(c, "Invalid credentials")
		return
	}

	uc.SendSuccessResponse(c, loginResp)
}

// @Summary Get User by ID
// @Description Get user details by ID
// @Tags User
// @Accept json
// @Produce json
// @Param id path string true "User ID"
// @Success 200 {object} api.ApiResponse{data=entity.User}
// @Failure 404 {object} api.ApiResponse
// @Router /api/users/{id} [get]
// @Security BearerAuth
func (uc *UserController) GetUserByID(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		uc.SendValidationError(c, "User ID is required")
		return
	}

	user, err := uc.userService.GetUserByID(c.Request.Context(), id)
	if err != nil {
		uc.SendNotFoundError(c, "User not found")
		return
	}

	uc.SendSuccessResponse(c, user)
}

// @Summary Update User
// @Description Update user information
// @Tags User
// @Accept json
// @Produce json
// @Param id path string true "User ID"
// @Param request body api.UpdateUserRequest true "Update request"
// @Success 200 {object} api.ApiResponse
// @Failure 400 {object} api.ApiResponse
// @Failure 404 {object} api.ApiResponse
// @Router /api/users/{id} [put]
// @Security BearerAuth
func (uc *UserController) UpdateUser(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		uc.SendValidationError(c, "User ID is required")
		return
	}

	var req api.UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		uc.SendValidationError(c, "Invalid request format")
		return
	}

	if err := uc.userService.UpdateUser(c.Request.Context(), id, req); err != nil {
		uc.SendInternalServerError(c, "Failed to update user")
		return
	}

	uc.SendSuccessResponse(c, gin.H{"message": "User updated successfully"})
}

// @Summary Delete User
// @Description Delete a user account
// @Tags User
// @Accept json
// @Produce json
// @Param id path string true "User ID"
// @Success 200 {object} api.ApiResponse
// @Failure 404 {object} api.ApiResponse
// @Router /api/users/{id} [delete]
// @Security BearerAuth
func (uc *UserController) DeleteUser(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		uc.SendValidationError(c, "User ID is required")
		return
	}

	if err := uc.userService.DeleteUser(c.Request.Context(), id); err != nil {
		uc.SendInternalServerError(c, "Failed to delete user")
		return
	}

	uc.SendSuccessResponse(c, gin.H{"message": "User deleted successfully"})
}

// @Summary List Users
// @Description List users with pagination
// @Tags User
// @Accept json
// @Produce json
// @Param limit query int false "Limit" default(10)
// @Param offset query int false "Offset" default(0)
// @Success 200 {object} api.ApiResponse{data=[]entity.User}
// @Router /api/users [get]
// @Security BearerAuth
func (uc *UserController) ListUsers(c *gin.Context) {
    limit := parseInt(c.Query("limit"), 10)
    offset := parseInt(c.Query("offset"), 0)

	users, err := uc.userService.ListUsers(c.Request.Context(), limit, offset)
	if err != nil {
		uc.SendInternalServerError(c, "Failed to list users")
		return
	}

	uc.SendSuccessResponse(c, users)
}

