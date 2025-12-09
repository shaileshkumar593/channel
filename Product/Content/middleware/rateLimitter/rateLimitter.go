package rateLimitter

import (
	"github.com/gin-gonic/gin"
	"golang.org/x/time/rate"
	"net/http"
	"sync"
)

// RateLimiter struct to hold the rate limiter for different endpoints
type RateLimiter struct {
	limiters map[string]*rate.Limiter
	mu       sync.Mutex
}

// RateLimitMiddleware creates a Gin middleware for rate limiting
func RateLimitMiddleware(rateLimiter *RateLimiter, endpoint string, rps int) gin.HandlerFunc {
	return func(c *gin.Context) {
		accountID := c.GetHeader("AccountId")
		if accountID == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "AccountId header is required"})
			c.Abort()
			return
		}

		limiter := rateLimiter.GetLimiter(accountID, endpoint, rps)
		if !limiter.Allow() {
			c.JSON(http.StatusTooManyRequests, gin.H{"error": "Rate limit exceeded"})
			c.Abort()
			return
		}

		c.Next()
	}
}

// NewRateLimiter initializes a RateLimiter
func NewRateLimiter() *RateLimiter {
	return &RateLimiter{
		limiters: make(map[string]*rate.Limiter),
	}
}

// GetLimiter returns the rate limiter for a specific account and endpoint
func (r *RateLimiter) GetLimiter(accountID, endpoint string, rps int) *rate.Limiter {
	key := accountID + ":" + endpoint
	r.mu.Lock()
	defer r.mu.Unlock()
	if limiter, exists := r.limiters[key]; exists {
		return limiter
	}
	limiter := rate.NewLimiter(rate.Limit(rps), rps)
	r.limiters[key] = limiter
	return limiter
}
