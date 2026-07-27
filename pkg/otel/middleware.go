package otel

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/wumuhengze/Yantai/pkg/log"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"
)

const (
	tracerName = "github.com/wumuhengze/Yantai/pkg/otel"
)

// ---------------------------------------------------------------------------
// Tracing middleware
// ---------------------------------------------------------------------------

// Tracing returns a Gin middleware that:
//  1. Extracts W3C trace context from incoming request headers
//  2. Creates/continues a span for each request
//  3. Sets standard span attributes: http.method, http.target, http.route,
//     http.status_code
//  4. Injects trace_id into the Go context via log.WithTraceID() so that
//     log.Ctx(ctx) automatically includes the trace ID
//  5. Calls c.Next() to continue the middleware chain
//
// Usage:
//
//	r := gin.Default()
//	r.Use(otel.Tracing())
func Tracing() gin.HandlerFunc {
	// Pre-allocate the propagator — it is stateless and goroutine-safe.
	propagator := otel.GetTextMapPropagator()
	tracer := otel.Tracer(tracerName)

	return func(c *gin.Context) {
		// Short-circuit if the global tracer provider is not initialised.
		// This makes Tracing() safe to register even when OTel is disabled.
		if TracerProvider() == nil {
			c.Next()
			return
		}

		req := c.Request

		// 1. Extract parent context from incoming headers (W3C TraceContext).
		parentCtx := propagator.Extract(req.Context(), propagation.HeaderCarrier(req.Header))

		// 2. Determine the span name. Prefer the Gin route pattern when
		//    available (e.g. "/api/v1/users/:id"), fall back to the raw path.
		spanName := c.FullPath()
		if spanName == "" {
			spanName = req.URL.Path
		}

		// 3. Start a new server span.
		ctx, span := tracer.Start(
			parentCtx,
			spanName,
			trace.WithSpanKind(trace.SpanKindServer),
		)
		defer span.End()

		// 4. Set request-level span attributes.
		span.SetAttributes(
			attribute.String("http.method", req.Method),
			attribute.String("http.target", req.URL.RequestURI()),
			attribute.String("http.route", spanName),
			attribute.String("http.scheme", scheme(req)),
			attribute.String("http.user_agent", req.UserAgent()),
		)

		// 5. Inject the trace ID into the Go context for log correlation.
		traceID := span.SpanContext().TraceID().String()
		if traceID != "" {
			ctx = log.WithTraceID(ctx, traceID)
		}

		// Replace the request context so that downstream handlers and
		// middleware see the span-aware context with trace_id injection.
		c.Request = req.WithContext(ctx)

		// 6. Execute the remaining handlers.
		c.Next()

		// 7. Record response attributes after the chain has completed.
		status := c.Writer.Status()
		span.SetAttributes(attribute.Int("http.status_code", status))

		// Mark 5xx spans as errors.
		if status >= http.StatusInternalServerError {
			span.SetAttributes(attribute.String("error.type", fmt.Sprintf("HTTP %d", status)))
		}
	}
}

// scheme returns the scheme (http or https) of the incoming request.
// It checks the X-Forwarded-Proto header first to support reverse proxies.
func scheme(r *http.Request) string {
	if fwd := r.Header.Get("X-Forwarded-Proto"); fwd != "" {
		return fwd
	}
	if r.TLS != nil {
		return "https"
	}
	return "http"
}
