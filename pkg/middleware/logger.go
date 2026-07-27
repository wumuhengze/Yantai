package middleware

import (
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/wumuhengze/Yantai/pkg/log"
)

// defaultSkipPaths lists URL paths that are skipped by Logger when no custom
// skip paths are provided.
var defaultSkipPaths = []string{"/health", "/ready", "/metrics"}

// Logger returns a Gin middleware that logs every HTTP request after it
// completes using log.Ctx.
//
// Fields logged: method, path, status, latency_ms, client_ip, user_agent.
// When the response status is >= 400 the error body size is also included.
//
// skipPaths allows callers to exclude certain paths (e.g. health checks).
// When nil, the default set {/health, /ready, /metrics} is used. To disable
// skipping entirely, pass an empty slice (not nil).
func Logger(skipPaths ...string) gin.HandlerFunc {
	skip := defaultSkipPaths
	if len(skipPaths) > 0 {
		skip = skipPaths
	}

	return func(c *gin.Context) {
		// Skip logging for health-check-like paths.
		path := c.Request.URL.Path
		for _, s := range skip {
			if path == s {
				c.Next()
				return
			}
		}

		start := time.Now()

		c.Next()

		latency := time.Since(start)
		status := c.Writer.Status()

		fields := []zap.Field{
			zap.String("method", c.Request.Method),
			zap.String("path", path),
			zap.Int("status", status),
			zap.Float64("latency_ms", float64(latency.Microseconds())/1000),
			zap.String("client_ip", c.ClientIP()),
			zap.String("user_agent", c.Request.UserAgent()),
		}

		if status >= 400 {
			fields = append(fields, zap.Int("body_size", c.Writer.Size()))
		}

		log.Ctx(c.Request.Context()).Info("request completed", fields...)
	}
}
