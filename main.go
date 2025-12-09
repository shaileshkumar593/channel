package main

import (
	"context"
	"errors"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"log"
	"net/http"
	"os"
	"os/signal"
	"swallow-channel/Product/Content/middleware/rateLimitter"
	"swallow-channel/config"
	"swallow-channel/datastore/postgres/odoo"
	"swallow-channel/endpoints"
	"swallow-channel/middleware"
	"swallow-channel/middleware/Logger"
	"syscall"
	"time"
)

func main() {
	// Initialize logger
	logger, err := Logger.InitializeLogger()
	if err != nil {
		log.Fatalf("can't initialize zap logger from main(): %v", err)
	}
	defer logger.Sync()

	// Load environment variables
	if err = config.LoadEnv(logger); err != nil {
		logger.Fatal("Error loading environment variables", zap.Error(err))
	}

	// Initialize database connection
	ctx := context.Background()
	db, err := odoo.InitializeDB(ctx, logger)
	if err != nil {
		logger.Fatal("Failed to initialize database", zap.Error(err))
	}
	defer func() {
		if err := db.Close(); err != nil {
			logger.Error("Failed to close database connection", zap.Error(err))
		}
	}()

	// Set Gin to release mode for optimized performance in production
	gin.SetMode(gin.ReleaseMode)
	router := gin.New() // Bare router without default logging middleware

	// Apply global middlewares
	router.Use(middleware.GlobalMiddlewares(logger, db))

	// Initialize and configure rate limiter
	rateLimiter := rateLimitter.NewRateLimiter()

	// Define service endpoints
	endpoints.ServiceEndpoints(router, rateLimiter)

	// Configure server port from environment variables
	port := os.Getenv("SERVER_PORT")
	if port == "" {
		port = "8080" // Default port if not specified
	}

	// Set up HTTP server with configured router and graceful shutdown
	srv := &http.Server{
		Addr:    ":" + port,
		Handler: router,
	}

	// Start server in a goroutine for non-blocking operation
	go func() {
		logger.Info("Starting server on port " + port)
		if err = srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Fatal("Server failed", zap.Error(err))
		}
	}()

	// Handle graceful shutdown on receiving SIGINT or SIGTERM signals
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	logger.Info("Shutting down server...")

	// Context with timeout for graceful shutdown
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err = srv.Shutdown(shutdownCtx); err != nil {
		logger.Fatal("Server shutdown failed", zap.Error(err))
	}
	logger.Info("Server exited gracefully")
}

// content and availability API -- GGT sends request to Trip to sync products and price information (provided by Yanolja in our case)
// order API -- Trip sends GGT request for order processing and preOrderCancel on the same product and price information synced with trip earlier
// Trip has its own error code and message table which needs to be sent to them as response in error reporting mechanism and similarly for success case
