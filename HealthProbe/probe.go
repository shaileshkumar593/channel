package HealthProbe

import (
	"github.com/gin-gonic/gin"
	"net/http"
)

// HealthCheckHandler handles the health check requests
func HealthCheckHandler(c *gin.Context) {
	// You can add more checks here, like database connectivity, external services, etc.
	c.JSON(http.StatusOK, gin.H{
		"status":  "healthy",
		"message": "Application is running smoothly",
	})
}
