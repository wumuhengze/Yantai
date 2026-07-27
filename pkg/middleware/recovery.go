// Package middleware provides Gin middleware components for the Yantai framework.
package middleware

import (
	"fmt"
	"net/http"
	"runtime/debug"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/wumuhengze/Yantai/pkg/errors"
	"github.com/wumuhengze/Yantai/pkg/log"
	"github.com/wumuhengze/Yantai/pkg/response"
)

// Recovery returns a Gin middleware that recovers from panics, logs the stack
// trace via log.Ctx, and returns an HTTP 500 response without exposing stack
// details to the client.
func Recovery() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if rec := recover(); rec != nil {
				stack := string(debug.Stack())

				log.Ctx(c.Request.Context()).Error(
					"panic recovered",
					zap.String("panic", formatRecover(rec)),
					zap.String("stack", stack),
					zap.String("path", c.Request.URL.Path),
				)

				c.AbortWithStatus(http.StatusInternalServerError)
				response.Error(c.Writer, c.Request, errors.NewBusiness(errors.CodeInternal, "internal server error"))
			}
		}()

		c.Next()
	}
}

// formatRecover converts a recover() value to a readable string.
func formatRecover(rec any) string {
	switch v := rec.(type) {
	case error:
		return v.Error()
	case string:
		return v
	default:
		return fmt.Sprintf("%+v", rec)
	}
}
