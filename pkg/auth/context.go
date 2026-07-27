package auth

import (
	"context"

	"github.com/wumuhengze/Yantai/pkg/log"
)

// ---------------------------------------------------------------------------
// Context keys (unexported type to prevent collisions)
// ---------------------------------------------------------------------------

// ctxKey is an unexported type used for context value keys to avoid
// collisions with keys defined in other packages.
type ctxKey string

const (
	keyUserID   ctxKey = "yantai:auth:user_id"
	keyUsername ctxKey = "yantai:auth:username"
	keyRole     ctxKey = "yantai:auth:role"
	keyClaims   ctxKey = "yantai:auth:claims"
)

// ---------------------------------------------------------------------------
// Context helpers
// ---------------------------------------------------------------------------

// WithUserContext injects user info into context.
// It stores the individual fields as well as a *Claims value for retrieval
// via ClaimsFromCtx. The user ID is also propagated to the log package so
// that log.Ctx(ctx) automatically includes the user_id field.
func WithUserContext(ctx context.Context, userID, username, role string) context.Context {
	ctx = context.WithValue(ctx, keyUserID, userID)
	ctx = context.WithValue(ctx, keyUsername, username)
	ctx = context.WithValue(ctx, keyRole, role)
	ctx = context.WithValue(ctx, keyClaims, &Claims{
		UserID:   userID,
		Username: username,
		Role:     role,
	})
	// Propagate to log package so structured logging picks up user_id.
	ctx = log.WithUserID(ctx, userID)
	return ctx
}

// UserIDFromCtx extracts user ID from context (useful in Gin middleware).
// Returns an empty string if not present.
func UserIDFromCtx(ctx context.Context) string {
	v, _ := ctx.Value(keyUserID).(string)
	return v
}

// ClaimsFromCtx extracts full claims from context.
// Returns nil if not present.
func ClaimsFromCtx(ctx context.Context) *Claims {
	v, _ := ctx.Value(keyClaims).(*Claims)
	return v
}
