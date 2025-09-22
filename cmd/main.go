package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go-nas-apps/internal/routes"
	"go-nas-apps/internal/util/common"

	_ "net/http/pprof"

    ginSwagger "github.com/swaggo/gin-swagger"
    swaggerFiles "github.com/swaggo/files"
)

// @title Go-NAS-Apps API
// @version 1.0
// @description A Network Attached Storage application API
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.url http://www.swagger.io/support
// @contact.email support@swagger.io

// @license.name MIT
// @license.url https://opensource.org/licenses/MIT

// @host localhost:8080
// @BasePath /api
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
func main() {
	// Initialize logger
	logger := log.New(os.Stdout, "[MAIN] ", log.LstdFlags)

	// Load environment variables
	if err := common.LoadEnv(); err != nil {
		logger.Fatal("Failed to load environment variables:", err)
	}

	// Get port from environment or use default
	port := common.GetEnv("PORT", "8080")
	appName := common.GetEnv("APP_NAME", "go-nas-apps")

	logger.Printf("Starting %s on port %s", appName, port)

	// Initialize router
	router := routes.NewRouter()

	// Swagger endpoint
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// pprof endpoint
	go func() {
		logger.Println("pprof server starting on :6060")
		if err := http.ListenAndServe(":6060", nil); err != nil {
			logger.Printf("pprof server failed: %v", err)
		}
	}()

	// Server configuration
	srv := &http.Server{
		Addr:    ":" + port,
		Handler: router,
	}

	// Start server in a goroutine
	go func() {
		logger.Printf("Server starting on http://localhost:%s", port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatalf("Server failed to start: %v", err)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	logger.Println("Shutting down server...")

	// Give outstanding requests a deadline for completion
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Attempt graceful shutdown
	if err := srv.Shutdown(ctx); err != nil {
		logger.Fatalf("Server forced to shutdown: %v", err)
	}

	logger.Println("Server exited")
}
