package middleware

import (
	"database/sql"
	"swallow-channel/Product/Content/middleware/errorHandler"
	"swallow-channel/Product/Content/middleware/rateLimitter"
	"swallow-channel/Product/Order/common/middleware/errorHandling"
	"swallow-channel/config"
	"swallow-channel/middleware/Logger"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func GlobalMiddlewares(logger *zap.Logger, db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Set Logger in context
		c.Set("logger", logger)
		c.Set("db", db)

		// Call each middleware function in sequence

		// Logger Middleware
		Logger.LoggingMiddleware(logger)(c)
		Logger.RequestIDMiddleware()
		Logger.RecoveryMiddleware(logger)(c)

		c.Next()
	}
}

func IncomingMiddlewares(logger *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {

		// Call each middleware function in sequence
		errorHandling.OrderErrorHandlerMiddleware(logger)(c)
		c.Next()
	}
}
func OutgoingMiddlewares(logger *zap.Logger, rateLimiter *rateLimitter.RateLimiter) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Call each middleware function in sequence
		// Error Handling Middleware
		errorHandler.ErrorHandlerMiddleware(logger)(c)

		// Encryption Middleware

		// Rate Limiting Middleware for Upload Image
		rateLimitter.RateLimitMiddleware(rateLimiter, "UploadImage", config.MaxUploadRate)(c)

		// Rate Limiting Middleware for Sync Product
		rateLimitter.RateLimitMiddleware(rateLimiter, "syncProduct", config.MaxUploadRate)(c)

		// Rate Limiting Middleware for Sync Package
		rateLimitter.RateLimitMiddleware(rateLimiter, "syncPackage", config.MaxUploadRate)(c)

		// Proceed to the next middleware or handler
		c.Next()
	}
}
