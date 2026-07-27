package middleware

import (
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

// CORSConfig defines the configuration options for the CORS middleware.
type CORSConfig struct {
	// AllowOrigins defines the list of origins that are allowed to make
	// cross-origin requests. An empty list means same-origin requests only
	// (the Access-Control-Allow-Origin header is not set).
	AllowOrigins []string

	// AllowMethods defines the HTTP methods allowed for cross-origin requests.
	// Default: GET, POST, PUT, DELETE, OPTIONS.
	AllowMethods []string

	// AllowHeaders defines the HTTP headers that can be sent in a cross-origin
	// request.
	// Default: Origin, Content-Type, Accept, Authorization, X-Request-ID.
	AllowHeaders []string

	// ExposeHeaders defines which headers are exposed to the browser.
	ExposeHeaders []string

	// AllowCredentials indicates whether the request can include credentials
	// (cookies, authorization headers, TLS client certificates).
	// When true, AllowOrigin must NOT be "*".
	// Default: false.
	AllowCredentials bool

	// MaxAge indicates how long (in seconds) the preflight response can be
	// cached by the browser. Default: 86400 (24 hours).
	MaxAge int
}

// DefaultCORSConfig returns a CORSConfig with sensible defaults.
//
//	AllowOrigins:     empty (same-origin only)
//	AllowMethods:     GET, POST, PUT, DELETE, OPTIONS
//	AllowHeaders:     Origin, Content-Type, Accept, Authorization, X-Request-ID
//	AllowCredentials: false
//	MaxAge:           86400
func DefaultCORSConfig() CORSConfig {
	return CORSConfig{
		AllowOrigins:     []string{},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization", "X-Request-ID"},
		AllowCredentials: false,
		MaxAge:           86400,
	}
}

// CORS returns a Gin middleware that configures Cross-Origin Resource Sharing
// (CORS) headers on every response and handles OPTIONS preflight requests.
//
// When AllowOrigins is empty the Access-Control-Allow-Origin header is not set,
// effectively restricting requests to the same origin.
//
// If AllowCredentials is true and AllowOrigins contains "*", the middleware
// panics at construction time — this is a deliberate safeguard because the
// HTTP specification forbids the combination of "Access-Control-Allow-Origin: *"
// and "Access-Control-Allow-Credentials: true".
func CORS(cfg CORSConfig) gin.HandlerFunc {
	// Safety check: credentials + wildcard is not allowed by the spec.
	if cfg.AllowCredentials {
		for _, origin := range cfg.AllowOrigins {
			if origin == "*" {
				panic("middleware/cors: AllowCredentials cannot be true when AllowOrigins includes \"*\"")
			}
		}
	}

	allowMethods := strings.Join(cfg.AllowMethods, ", ")
	allowHeaders := strings.Join(cfg.AllowHeaders, ", ")
	exposeHeaders := strings.Join(cfg.ExposeHeaders, ", ")
	maxAge := strconv.Itoa(cfg.MaxAge)

	// Pre-compute whether we should set a static origin.
	setOrigin := len(cfg.AllowOrigins) > 0
	staticOrigin := len(cfg.AllowOrigins) == 1 && cfg.AllowOrigins[0] != "*"
	var originValue string
	if staticOrigin {
		originValue = cfg.AllowOrigins[0]
	} else if !staticOrigin && setOrigin {
		// Multiple origins or "*" — handled per-request below.
	}

	return func(c *gin.Context) {
		origin := c.Request.Header.Get("Origin")

		// --- Access-Control-Allow-Origin ---
		if setOrigin {
			if staticOrigin {
				c.Header("Access-Control-Allow-Origin", originValue)
			} else if len(cfg.AllowOrigins) == 1 && cfg.AllowOrigins[0] == "*" {
				c.Header("Access-Control-Allow-Origin", "*")
			} else {
				// Multiple origins: echo back the request origin if allowed.
				for _, allowed := range cfg.AllowOrigins {
					if allowed == origin {
						c.Header("Access-Control-Allow-Origin", origin)
						break
					}
				}
			}
		}

		// --- Access-Control-Allow-Credentials ---
		if cfg.AllowCredentials {
			c.Header("Access-Control-Allow-Credentials", "true")
		}

		// --- Access-Control-Expose-Headers ---
		if exposeHeaders != "" {
			c.Header("Access-Control-Expose-Headers", exposeHeaders)
		}

		// --- Preflight (OPTIONS) ---
		if c.Request.Method == "OPTIONS" {
			if allowMethods != "" {
				c.Header("Access-Control-Allow-Methods", allowMethods)
			}
			if allowHeaders != "" {
				c.Header("Access-Control-Allow-Headers", allowHeaders)
			}
			c.Header("Access-Control-Max-Age", maxAge)
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	}
}
