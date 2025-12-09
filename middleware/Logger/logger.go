package Logger

import (
	"bufio"
	"bytes"
	"context"
	"io"
	"net/http"
	"os"
	"runtime/debug"
	"swallow-channel/Product/Content/common/constant"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

// LoggingMiddleware creates a Gin middleware for logging using Zap and includes context cancellation tracing.
func LoggingMiddleware(logger *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Bypass health check endpoint.
		if c.Request.URL.Path == "/health-check" && c.Request.Method == "GET" {
			c.Next()
			return
		}

		start := time.Now()

		// Log headers.
		headers := c.Request.Header

		method := c.Request.Method
		requiresBody := method == http.MethodPost || method == http.MethodPut || method == http.MethodPatch

		// ----- Empty-body guard (handles Content-Length: 0 and chunked) -----
		if c.Request == nil || c.Request.Body == nil || c.Request.Body == http.NoBody || c.Request.ContentLength == 0 {
			if requiresBody {
				logger.Warn("empty request body")
				c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "empty request body"})
				return
			}
			// Ensure Body isn't nil for downstream.
			c.Request.Body = http.NoBody
		}

		var bodyBytes []byte
		var bodyString string

		// Only try to read if we still have a body to read.
		if c.Request.Body != nil && c.Request.Body != http.NoBody {
			br := bufio.NewReader(c.Request.Body)
			if _, err := br.Peek(1); err == io.EOF {
				// Truly empty (e.g., chunked with no data)
				if requiresBody {
					logger.Warn("empty request body (EOF)")
					c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "empty request body"})
					return
				}
				// For non-body methods, reset to NoBody and continue.
				c.Request.Body = http.NoBody
			} else if err != nil {
				logger.Error("failed to read request body", zap.Error(err))
				c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "failed to read request body"})
				return
			} else {
				// Read the request body.
				var readErr error
				bodyBytes, readErr = io.ReadAll(br)
				if readErr != nil {
					logger.Error("failed to read request body", zap.Error(readErr))
					c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "failed to read request body"})
					return
				}
				bodyString = string(bodyBytes)

				// Reset the request body so it can be read again downstream.
				c.Request.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))
			}
		}

		// Proceed to the next middleware or handler.
		c.Next()

		// Calculate request duration.
		latency := time.Since(start)
		if os.Getenv("GO_ENV") == constant.GoDevEnv {
			// Log request details, including headers.
			logger.Info("request details",
				zap.String("method", method),
				zap.String("path", c.Request.URL.Path),
				zap.Int("status", c.Writer.Status()),
				zap.Duration("latency", latency),
				zap.String("client_ip", c.ClientIP()),
				zap.Any("headers", headers),
				zap.String("body", bodyString),
			)
		} else {
			// Log request details, including headers.
			logger.Info("request details",
				zap.String("method", method),
				zap.String("path", c.Request.URL.Path),
				zap.Int("status", c.Writer.Status()),
				zap.Duration("latency", latency),
				zap.String("client_ip", c.ClientIP()),
				zap.Any("headers", headers),
			)
		}

	}
}

// WithCancelTrace wraps context.WithCancel so that when the cancel function is invoked,
// it logs a stack trace showing where the cancellation was triggered.
// This is useful for pinpointing where a context cancellation originates.
func WithCancelTrace(logger *zap.Logger, parent context.Context) (context.Context, context.CancelFunc) {
	// Create a context with cancellation.
	ctx, cancel := context.WithCancel(parent)
	// Capture the creation stack trace.
	creationTrace := debug.Stack()

	// Return a wrapped cancel function that logs both creation and cancellation stack traces.
	return ctx, func() {
		logger.Error("Cancelling context",
			zap.String("creationStack", string(creationTrace)),
			zap.String("cancelStack", string(debug.Stack())),
		)
		cancel()
	}
}

// RecoveryMiddleware recovers from panics and logs them
func RecoveryMiddleware(logger *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				logger.Error("Recovered from panic",
					zap.Any("error", err),
					zap.ByteString("stack", debug.Stack()),
				)
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
			}
		}()
		c.Next()
	}
}

// RequestIDMiddleware injects a unique request ID into every HTTP request.
func RequestIDMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		requestID := uuid.New().String()
		c.Set("RequestID", requestID)
		c.Writer.Header().Set("X-Request-ID", requestID)
		c.Next()
	}
}
