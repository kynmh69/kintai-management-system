package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/labstack/echo/v4"
	echomw "github.com/labstack/echo/v4/middleware"

	"github.com/hirokikayanuma/timecard-system/backend/internal/config"
	"github.com/hirokikayanuma/timecard-system/backend/internal/handler"
	"github.com/hirokikayanuma/timecard-system/backend/internal/infrastructure/cache"
	"github.com/hirokikayanuma/timecard-system/backend/internal/infrastructure/database"
	"github.com/hirokikayanuma/timecard-system/backend/internal/infrastructure/logger"
	"github.com/hirokikayanuma/timecard-system/backend/internal/middleware"
	"github.com/hirokikayanuma/timecard-system/backend/internal/repository"
	"github.com/hirokikayanuma/timecard-system/backend/internal/service"
)

func main() {
	// Initialize logger
	logger.Init(logger.DefaultConfig())

	// Load configuration
	cfg := config.Load()

	// Initialize database connection
	db, err := database.NewConnection(&cfg.Database)
	if err != nil {
		logger.Fatal().Err(err).Msg("Failed to connect to database")
	}
	defer database.Close(db)

	// Initialize Redis connection
	redisClient, err := cache.NewConnection(&cfg.Redis)
	if err != nil {
		logger.Fatal().Err(err).Msg("Failed to connect to Redis")
	}
	defer cache.Close(redisClient)

	// Create session manager
	sessionManager := cache.NewSessionManager(redisClient, time.Duration(cfg.Session.Duration)*time.Hour)

	// Initialize repositories
	userRepo := repository.NewUserRepository(db)
	attendanceRepo := repository.NewAttendanceRepository(db)

	// Initialize services
	authService := service.NewAuthService(userRepo, sessionManager)
	attendanceService := service.NewAttendanceService(attendanceRepo)
	adminService := service.NewAdminService(userRepo, attendanceRepo)

	// Initialize middleware
	authMiddleware := middleware.NewAuthMiddleware(authService)

	// Initialize handlers
	authHandler := handler.NewAuthHandler(authService, cfg.Session.Duration*3600) // Convert hours to seconds
	attendanceHandler := handler.NewAttendanceHandler(attendanceService)
	adminHandler := handler.NewAdminHandler(adminService)

	// Create Echo instance
	e := echo.New()
	e.HideBanner = true

	// Global middleware
	e.Use(middleware.RequestID())
	e.Use(middleware.DefaultResponseTime())
	e.Use(echomw.Recover())
	e.Use(echomw.TimeoutWithConfig(echomw.TimeoutConfig{
		Timeout: 30 * time.Second,
	}))

	// CORS middleware
	e.Use(middleware.DefaultCORS())

	// Health check endpoint
	e.GET("/health", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{
			"status": "healthy",
		})
	})

	// API v1 route group
	v1 := e.Group("/api/v1")

	// Auth routes
	authGroup := v1.Group("/auth")
	authHandler.Register(authGroup, authMiddleware)

	// Attendance routes
	attendance := v1.Group("/attendance")
	attendance.Use(authMiddleware.Authenticate)
	attendanceHandler.Register(attendance)

	// Admin routes
	admin := v1.Group("/admin")
	admin.Use(authMiddleware.Authenticate, authMiddleware.RequireAdmin)
	adminHandler.Register(admin)

	// Graceful shutdown
	go func() {
		logger.Info().Str("port", cfg.Server.Port).Msg("Starting server")
		if err := e.Start(":" + cfg.Server.Port); err != nil && err != http.ErrServerClosed {
			logger.Fatal().Err(err).Msg("Failed to start server")
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info().Msg("Shutting down server...")

	// Give outstanding requests 10 seconds to complete
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := e.Shutdown(ctx); err != nil {
		logger.Fatal().Err(err).Msg("Server forced to shutdown")
	}

	logger.Info().Msg("Server exited")
}
