package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"venturo-go-skeleton/internal/config"
	"venturo-go-skeleton/internal/handler/amqp"
	httpHandler "venturo-go-skeleton/internal/handler/http"
	"venturo-go-skeleton/internal/middleware"
	"venturo-go-skeleton/pkg/cache"
	"venturo-go-skeleton/pkg/database"
	"venturo-go-skeleton/pkg/logger"
	"venturo-go-skeleton/pkg/queue"
	"venturo-go-skeleton/pkg/validator"

	"github.com/gin-contrib/cors"
	"github.com/gin-contrib/gzip"
	ginlogger "github.com/gin-contrib/logger"
	"github.com/gin-contrib/pprof"
	"github.com/gin-contrib/requestid"
	"github.com/gin-contrib/secure"
	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.GetConfig()

	// Initialize logger
	logger.InitLogger()

	// Initialize database
	database.InitDatabase(cfg)

	// Initialize Redis cache
	cache.InitRedis(cfg)

	// Initialize validator
	validator.InitValidator()

	// Initialize RabbitMQ (if enabled)
	if cfg.RabbitMQ.Enabled {
		if err := queue.InitRabbitMQ(cfg); err != nil {
			log.Fatalf("Failed to initialize RabbitMQ: %v", err)
		}
	}

	log.Println("Database connection established successfully")
	log.Println("Note: Run 'make migrate-up' to apply database migrations")

	// Set Gin mode based on environment
	if cfg.Server.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.Default()

	// Phase 1 Middleware - Order matters!

	// 1. Request ID (should be first for tracing)
	r.Use(requestid.New())

	// 2. Strip trailing slash before routing (prevents CORS redirect issues)
	r.Use(middleware.StripTrailingSlash())

	// 3. HTTP Request/Response logging with gin-contrib/logger
	r.Use(ginlogger.SetLogger(
		ginlogger.WithUTC(true),
		ginlogger.WithSkipPath([]string{"/health", "/metrics"}),
	))

	// 4. Security headers
	r.Use(secure.New(secure.Config{
		SSLRedirect:          cfg.Server.AppEnv == "production",
		STSSeconds:           315360000,
		STSIncludeSubdomains: true,
		FrameDeny:            true,
		ContentTypeNosniff:   true,
		BrowserXssFilter:     true,
		ReferrerPolicy:       "strict-origin-when-cross-origin",
	}))

	// 5. Gzip compression
	r.Use(gzip.Gzip(gzip.DefaultCompression))

	// 6. Performance profiling (development only)
	if cfg.Server.AppEnv != "production" {
		pprof.Register(r) // Adds /debug/pprof/* endpoints
		log.Println("Performance profiling enabled at /debug/pprof/")
	}

	// 7. CORS middleware with secure configuration
	r.Use(cors.New(cors.Config{
		AllowOrigins:     cfg.CORS.AllowedOrigins,
		AllowMethods:     cfg.CORS.AllowedMethods,
		AllowHeaders:     cfg.CORS.AllowedHeaders,
		AllowCredentials: cfg.CORS.AllowCredentials,
		MaxAge:           12 * 3600, // 12 hours preflight cache
	}))

	// 8. Recovery middleware (should be last in middleware chain)
	r.Use(gin.Recovery())
	

	// Setup HTTP routes (initializes publisher email service internally)
	httpHandler.SetupRoutes(r, cfg)

	// Start AMQP consumers (initializes consumer email service internally)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	if err := amqp.StartConsumers(ctx, cfg); err != nil {
		log.Fatalf("Failed to start AMQP consumers: %v", err)
	}

	// Create HTTP server
	port := fmt.Sprintf(":%s", cfg.Server.Port)
	srv := &http.Server{
		Addr:    port,
		Handler: r,
	}

	// Run HTTP server in goroutine
	go func() {
		log.Printf("Server starting on port %s", cfg.Server.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	// Setup graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")

	// Cancel context for AMQP consumers
	cancel()

	// Shutdown HTTP server with timeout
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("Server forced to shutdown: %v", err)
	} else {
		log.Println("HTTP server shutdown successfully")
	}

	// Close RabbitMQ connection
	if cfg.RabbitMQ.Enabled {
		if err := queue.CloseRabbitMQ(); err != nil {
			log.Printf("Error closing RabbitMQ: %v", err)
		}
	}

	// Close Redis connection
	if err := cache.CloseRedis(); err != nil {
		log.Printf("Error closing Redis: %v", err)
	}

	// Close database connection
	if err := database.CloseDatabase(); err != nil {
		log.Printf("Error closing database: %v", err)
	}

	log.Println("Server shutdown complete")
}
