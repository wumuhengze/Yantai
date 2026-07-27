package middleware

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/wumuhengze/Yantai/pkg/log"
)

// RequestID returns a Gin middleware that ensures every request carries a
// unique identifier.
//
// It reads the X-Request-ID header (case-insensitive). If present, that value
// is used; otherwise a new UUID (RFC 4122) is generated via google/uuid.
// The ID is stored in the request context via log.WithRequestID and set on the
// response via the X-Request-ID header.
func RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Try to read an existing request ID from the incoming headers.
		id := c.GetHeader("X-Request-ID")
		if id == "" {
			id = uuid.New().String()
		}

		// Store the ID in the context so that log.Ctx will pick it up.
		ctx := log.WithRequestID(c.Request.Context(), id)
		c.Request = c.Request.WithContext(ctx)

		// Echo the ID back in the response.
		c.Header("X-Request-ID", id)

		c.Next()
	}
}
