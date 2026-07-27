package middleware

import (
	"github.com/gin-gonic/gin"
	"github.com/wumuhengze/Yantai/pkg/errors"
	"github.com/wumuhengze/Yantai/pkg/response"
)

// RateLimiter is the interface for rate limiting strategies.
// Implementations can use token bucket, sliding window, leaky bucket, etc.
type RateLimiter interface {
	// Allow returns true if the request identified by key is permitted,
	// false if it exceeds the configured rate limit.
	Allow(key string) bool
}

// RateLimit returns a Gin middleware that enforces rate limits using the
// provided RateLimiter strategy.
//
// keyFunc extracts a rate limit key from the request (e.g., client IP, user ID,
// or a combination). If keyFunc is nil, a default that returns c.ClientIP() is
// used.
//
// When the limit is exceeded the request is aborted with HTTP 429 and a
// business error is returned via response.Error.
func RateLimit(limiter RateLimiter, keyFunc func(c *gin.Context) string) gin.HandlerFunc {
	if keyFunc == nil {
		keyFunc = func(c *gin.Context) string {
			return c.ClientIP()
		}
	}

	return func(c *gin.Context) {
		key := keyFunc(c)
		if !limiter.Allow(key) {
			c.Abort()
			response.Error(
				c.Writer,
				c.Request,
				errors.NewBusiness(42900, "too many requests"),
			)
			return
		}

		c.Next()
	}
}
