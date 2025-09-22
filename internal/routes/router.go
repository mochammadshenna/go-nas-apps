package routes

import (
	"log"

	"go-nas-apps/internal/app/database"
	"go-nas-apps/internal/app/middleware"
	"go-nas-apps/internal/controller"
	"go-nas-apps/internal/repository"
	"go-nas-apps/internal/service"
	"go-nas-apps/internal/util/cache"
	"go-nas-apps/internal/util/validator"

	"github.com/gin-gonic/gin"
)

// NewRouter creates and configures the Gin router with all routes and middleware
func NewRouter() *gin.Engine {
	// Initialize dependencies
	db := database.NewDB()
	cacheClient := database.NewRedisDB()
	redisCache := cache.NewRedisCache(cacheClient)
	validatorInstance := validator.New()

	// Initialize repositories
	userRepo := repository.NewUserRepository(db)
	fileRepo := repository.NewFileRepository(db)
	systemRepo := repository.NewSystemRepository(db)

	// Initialize services
	userService := service.NewUserService(userRepo, redisCache, validatorInstance)
	fileService := service.NewFileService(fileRepo, redisCache)
	systemService := service.NewSystemService(systemRepo, redisCache)

	// Initialize controllers
	userController := controller.NewUserController(userService)
	fileController := controller.NewFileController(fileService)
	systemController := controller.NewSystemController(systemService)
	healthController := controller.NewHealthController()

	// Setup router
	router := gin.New()

	// Global middleware
	router.Use(gin.Recovery())
	router.Use(middleware.Logger())
	router.Use(middleware.CORSMiddleware())
	router.Use(middleware.SecurityHeadersMiddleware())

	// API v1 routes
	apiV1 := router.Group("/api/v1")
	{
		// Health routes (no auth required)
		apiV1.GET("/health", healthController.HealthCheck)
		apiV1.GET("/ready", healthController.ReadinessCheck)

		// Auth routes
		auth := apiV1.Group("/auth")
		{
			auth.POST("/login", userController.LoginUser)
		}

		// Protected routes (require authentication)
		protected := apiV1.Group("")
		protected.Use(middleware.JWTAuth())
		{
			// User routes
			protected.POST("/users", userController.CreateUser)
			protected.GET("/users", userController.ListUsers)
			protected.GET("/users/:id", userController.GetUserByID)
			protected.PUT("/users/:id", userController.UpdateUser)
			protected.DELETE("/users/:id", userController.DeleteUser)

			// File routes
			protected.POST("/files/upload", fileController.UploadFile)
			protected.GET("/files", fileController.ListFiles)
			protected.GET("/files/:id", fileController.GetFileByID)
			protected.DELETE("/files/:id", fileController.DeleteFile)

			// System routes
			protected.GET("/system/stats", systemController.GetSystemStats)
			protected.GET("/system/stats/history", systemController.GetSystemStatsHistory)
		}
	}

	log.Println("Router configured successfully")
	return router
}
