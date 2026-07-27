package log

import (
	"context"

	"go.uber.org/zap"
)

// ctxKey is an unexported type to prevent key collisions across packages.
type ctxKey string

const (
	keyTraceID   ctxKey = "yantai:trace_id"
	keyUserID    ctxKey = "yantai:user_id"
	keySpanID    ctxKey = "yantai:span_id"
	keyRequestID ctxKey = "yantai:request_id"
)

// WithTraceID returns a child context carrying the given trace ID.
// The trace ID is automatically extracted and logged when using Ctx(),
// InfoContext(), DebugContext(), etc.
func WithTraceID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, keyTraceID, id)
}

// TraceIDFromCtx extracts the trace ID previously set via WithTraceID.
// Returns an empty string if not present.
func TraceIDFromCtx(ctx context.Context) string {
	v, _ := ctx.Value(keyTraceID).(string)
	return v
}

// WithUserID returns a child context carrying the given user ID.
func WithUserID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, keyUserID, id)
}

// UserIDFromCtx extracts the user ID previously set via WithUserID.
// Returns an empty string if not present.
func UserIDFromCtx(ctx context.Context) string {
	v, _ := ctx.Value(keyUserID).(string)
	return v
}

// WithSpanID returns a child context carrying the given span ID.
func WithSpanID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, keySpanID, id)
}

// SpanIDFromCtx extracts the span ID previously set via WithSpanID.
// Returns an empty string if not present.
func SpanIDFromCtx(ctx context.Context) string {
	v, _ := ctx.Value(keySpanID).(string)
	return v
}

// WithRequestID returns a child context carrying the given request ID.
func WithRequestID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, keyRequestID, id)
}

// RequestIDFromCtx extracts the request ID previously set via WithRequestID.
// Returns an empty string if not present.
func RequestIDFromCtx(ctx context.Context) string {
	v, _ := ctx.Value(keyRequestID).(string)
	return v
}

// extractContextFields walks known context keys and returns zap fields
// for each non-empty value. Called automatically by Ctx() and the
// XxxContext() convenience functions.
func extractContextFields(ctx context.Context) []zap.Field {
	if ctx == nil {
		return nil
	}
	var fields []zap.Field
	if v := TraceIDFromCtx(ctx); v != "" {
		fields = append(fields, zap.String("trace_id", v))
	}
	if v := UserIDFromCtx(ctx); v != "" {
		fields = append(fields, zap.String("user_id", v))
	}
	if v := SpanIDFromCtx(ctx); v != "" {
		fields = append(fields, zap.String("span_id", v))
	}
	if v := RequestIDFromCtx(ctx); v != "" {
		fields = append(fields, zap.String("request_id", v))
	}
	return fields
}
