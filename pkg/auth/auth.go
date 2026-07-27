// Package auth provides JWT-based authentication primitives for the Yantai framework.
//
// It supports token generation (HS256), parsing, and context-based user info
// injection suitable for use in Gin middleware.
package auth

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/wumuhengze/Yantai/pkg/log"
)

// ---------------------------------------------------------------------------
// Config
// ---------------------------------------------------------------------------

// Config holds the JWT authentication configuration.
// It carries mapstructure tags for direct viper unmarshaling.
type Config struct {
	// Secret is the HMAC signing key. Required.
	Secret string `mapstructure:"secret"`

	// Expiration is the token lifetime in seconds. Default: 7200 (2 hours).
	Expiration int `mapstructure:"expiration"`

	// Issuer is the "iss" claim value. Default: "yantai".
	Issuer string `mapstructure:"issuer"`
}

// DefaultConfig returns a Config populated with sensible defaults.
func DefaultConfig() *Config {
	return &Config{
		Expiration: 7200,
		Issuer:     "yantai",
	}
}

// ---------------------------------------------------------------------------
// Claims
// ---------------------------------------------------------------------------

// Claims extends jwt.RegisteredClaims with application-specific fields.
type Claims struct {
	jwt.RegisteredClaims
	UserID   string `json:"user_id,omitempty"`
	Username string `json:"username,omitempty"`
	Role     string `json:"role,omitempty"`
}

// ---------------------------------------------------------------------------
// Global state
// ---------------------------------------------------------------------------

var (
	globalSecret []byte
	globalExpiry time.Duration
	globalIssuer string
)

// ---------------------------------------------------------------------------
// Initialization
// ---------------------------------------------------------------------------

// Init initializes the JWT signing key and options from the provided config.
// Must be called before GenerateToken or ParseToken. Pass nil to use defaults.
func Init(cfg *Config) {
	if cfg == nil {
		cfg = DefaultConfig()
	}
	if cfg.Expiration <= 0 {
		cfg.Expiration = 7200
	}
	if cfg.Issuer == "" {
		cfg.Issuer = "yantai"
	}

	globalSecret = []byte(cfg.Secret)
	globalExpiry = time.Duration(cfg.Expiration) * time.Second
	globalIssuer = cfg.Issuer
}

// ---------------------------------------------------------------------------
// Token generation
// ---------------------------------------------------------------------------

// GenerateToken creates a signed JWT token for the given userID.
// Uses the configured secret and expiration. Returns the signed token string.
func GenerateToken(userID string) (string, error) {
	now := time.Now()
	claims := &Claims{
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Add(globalExpiry)),
			IssuedAt:  jwt.NewNumericDate(now),
			Issuer:    globalIssuer,
			Subject:   userID,
		},
		UserID: userID,
	}
	return GenerateTokenWithClaims(claims)
}

// GenerateTokenWithClaims creates a token with custom claims.
func GenerateTokenWithClaims(claims *Claims) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString(globalSecret)
	if err != nil {
		log.Errorf("auth: failed to sign token: %v", err)
		return "", err
	}
	return tokenString, nil
}

// ---------------------------------------------------------------------------
// Token parsing
// ---------------------------------------------------------------------------

// ParseToken validates and returns claims from a token string.
// It verifies the signature, checks that the signing method is HMAC (HS256),
// and validates standard claims (exp, iat, iss).
func ParseToken(tokenString string) (*Claims, error) {
	claims := &Claims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("auth: unexpected signing method")
		}
		return globalSecret, nil
	})
	if err != nil {
		log.Errorf("auth: failed to parse token: %v", err)
		return nil, err
	}
	if !token.Valid {
		return nil, errors.New("auth: invalid token")
	}
	return claims, nil
}
