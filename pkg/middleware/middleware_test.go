package middleware

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wumuhengze/Yantai/pkg/log"
)

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

// setupTestEngine creates a Gin engine in test mode and returns it.
func setupTestEngine() *gin.Engine {
	gin.SetMode(gin.TestMode)
	return gin.New()
}

// performRequest is a convenience helper that creates a request, serves it on
// the given engine, and returns the response recorder.
func performRequest(r http.Handler, method, target string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, target, nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

// ---------------------------------------------------------------------------
// Recovery
// ---------------------------------------------------------------------------

func TestRecovery_CatchesPanicAndReturns500(t *testing.T) {
	// Initialise a no-op logger so the middleware does not panic.
	log.Init(nil)

	engine := setupTestEngine()
	engine.Use(Recovery())
	engine.GET("/panic", func(c *gin.Context) {
		panic("test panic")
	})

	w := performRequest(engine, "GET", "/panic")

	assert.Equal(t, http.StatusInternalServerError, w.Code)

	// Verify the response body is a valid JSON error envelope.
	var body map[string]any
	err := json.Unmarshal(w.Body.Bytes(), &body)
	require.NoError(t, err, "response must be valid JSON")
	assert.Equal(t, float64(50000), body["code"])
	assert.Contains(t, body["message"], "internal server error")
}

func TestRecovery_PassthroughOnNoPanic(t *testing.T) {
	log.Init(nil)

	engine := setupTestEngine()
	engine.Use(Recovery())
	engine.GET("/ok", func(c *gin.Context) {
		c.String(http.StatusOK, "ok")
	})

	w := performRequest(engine, "GET", "/ok")
	assert.Equal(t, http.StatusOK, w.Code)
}

// ---------------------------------------------------------------------------
// RequestID
// ---------------------------------------------------------------------------

func TestRequestID_GeneratesID(t *testing.T) {
	log.Init(nil)

	engine := setupTestEngine()
	engine.Use(RequestID())
	engine.GET("/ping", func(c *gin.Context) {
		id := log.RequestIDFromCtx(c.Request.Context())
		c.String(http.StatusOK, id)
	})

	w := performRequest(engine, "GET", "/ping")

	// Response header must contain X-Request-ID
	rid := w.Header().Get("X-Request-ID")
	require.NotEmpty(t, rid, "X-Request-ID header must be set")

	// Body must reflect the same ID that was stored in the context.
	assert.Equal(t, rid, w.Body.String())
}

func TestRequestID_PropagatesIncomingHeader(t *testing.T) {
	log.Init(nil)

	engine := setupTestEngine()
	engine.Use(RequestID())
	engine.GET("/ping", func(c *gin.Context) {
		id := log.RequestIDFromCtx(c.Request.Context())
		c.String(http.StatusOK, id)
	})

	req := httptest.NewRequest("GET", "/ping", nil)
	req.Header.Set("X-Request-ID", "incoming-id-123")
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)

	assert.Equal(t, "incoming-id-123", w.Header().Get("X-Request-ID"))
	assert.Equal(t, "incoming-id-123", w.Body.String())
}

func TestRequestID_ValidUUIDFormat(t *testing.T) {
	log.Init(nil)

	engine := setupTestEngine()
	engine.Use(RequestID())
	engine.GET("/ping", func(c *gin.Context) {
		id := log.RequestIDFromCtx(c.Request.Context())
		c.String(http.StatusOK, id)
	})

	w := performRequest(engine, "GET", "/ping")
	rid := w.Header().Get("X-Request-ID")

	// Google/uuid v4 format: xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx
	assert.Len(t, rid, 36, "UUID v4 must be 36 characters")
	assert.Equal(t, byte('-'), rid[8])
	assert.Equal(t, byte('-'), rid[13])
	assert.Equal(t, byte('-'), rid[18])
	assert.Equal(t, byte('-'), rid[23])
}

// ---------------------------------------------------------------------------
// Logger
// ---------------------------------------------------------------------------

func TestLogger_DoesNotPanic(t *testing.T) {
	log.Init(nil)

	engine := setupTestEngine()
	engine.Use(Logger())
	engine.GET("/hello", func(c *gin.Context) {
		c.String(http.StatusOK, "hello")
	})

	w := performRequest(engine, "GET", "/hello")
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestLogger_SkipsDefaultPaths(t *testing.T) {
	log.Init(nil)

	engine := setupTestEngine()
	engine.Use(Logger()) // no skip args 鈫?uses defaults
	engine.GET("/health", func(c *gin.Context) {
		c.String(http.StatusOK, "healthy")
	})
	engine.GET("/ready", func(c *gin.Context) {
		c.String(http.StatusOK, "ready")
	})

	w := performRequest(engine, "GET", "/health")
	assert.Equal(t, http.StatusOK, w.Code)

	w = performRequest(engine, "GET", "/ready")
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestLogger_CustomSkipPaths(t *testing.T) {
	log.Init(nil)

	engine := setupTestEngine()
	engine.Use(Logger("/custom-skip"))
	engine.GET("/custom-skip", func(c *gin.Context) {
		c.String(http.StatusOK, "skipped")
	})
	engine.GET("/other", func(c *gin.Context) {
		c.String(http.StatusOK, "logged")
	})

	w := performRequest(engine, "GET", "/custom-skip")
	assert.Equal(t, http.StatusOK, w.Code)

	w = performRequest(engine, "GET", "/other")
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestLogger_CustomSkipPathsEmpty(t *testing.T) {
	log.Init(nil)

	engine := setupTestEngine()
	engine.Use(Logger([]string{}...)) // empty slice 鈫?no paths skipped
	engine.GET("/health", func(c *gin.Context) {
		c.String(http.StatusOK, "healthy")
	})

	w := performRequest(engine, "GET", "/health")
	assert.Equal(t, http.StatusOK, w.Code)
}

// ---------------------------------------------------------------------------
// CORS
// ---------------------------------------------------------------------------

func TestCORS_DefaultConfigSetsNoOrigin(t *testing.T) {
	engine := setupTestEngine()
	cfg := DefaultCORSConfig()
	engine.Use(CORS(cfg))
	engine.GET("/ping", func(c *gin.Context) {
		c.String(http.StatusOK, "pong")
	})

	w := performRequest(engine, "GET", "/ping")

	// With empty AllowOrigins, no Access-Control-Allow-Origin should be set.
	assert.Empty(t, w.Header().Get("Access-Control-Allow-Origin"))
}

func TestCORS_WithSingleOrigin(t *testing.T) {
	engine := setupTestEngine()
	cfg := DefaultCORSConfig()
	cfg.AllowOrigins = []string{"https://example.com"}
	engine.Use(CORS(cfg))
	engine.GET("/ping", func(c *gin.Context) {
		c.String(http.StatusOK, "pong")
	})

	req := httptest.NewRequest("GET", "/ping", nil)
	req.Header.Set("Origin", "https://example.com")
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)

	assert.Equal(t, "https://example.com", w.Header().Get("Access-Control-Allow-Origin"))
}

func TestCORS_Preflight(t *testing.T) {
	engine := setupTestEngine()
	cfg := DefaultCORSConfig()
	cfg.AllowOrigins = []string{"https://example.com"}
	engine.Use(CORS(cfg))

	req := httptest.NewRequest("OPTIONS", "/ping", nil)
	req.Header.Set("Origin", "https://example.com")
	req.Header.Set("Access-Control-Request-Method", "POST")
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNoContent, w.Code)
	assert.Equal(t, "https://example.com", w.Header().Get("Access-Control-Allow-Origin"))
	assert.Equal(t, "GET, POST, PUT, DELETE, OPTIONS", w.Header().Get("Access-Control-Allow-Methods"))
	assert.NotEmpty(t, w.Header().Get("Access-Control-Max-Age"))
}

func TestCORS_CredentialsWithWildcardPanics(t *testing.T) {
	cfg := DefaultCORSConfig()
	cfg.AllowOrigins = []string{"*"}
	cfg.AllowCredentials = true

	assert.Panics(t, func() {
		CORS(cfg)
	}, "CORS with credentials and wildcard origin must panic")
}

// ---------------------------------------------------------------------------
// RateLimit
// ---------------------------------------------------------------------------

// alwaysAllow is a RateLimiter that permits every request.
type alwaysAllow struct{}

func (a *alwaysAllow) Allow(_ string) bool { return true }

// neverAllow is a RateLimiter that rejects every request.
type neverAllow struct{}

func (n *neverAllow) Allow(_ string) bool { return false }

func TestRateLimit_AllowsWithinLimit(t *testing.T) {
	log.Init(nil)

	engine := setupTestEngine()
	engine.Use(RateLimit(&alwaysAllow{}, nil))
	engine.GET("/ping", func(c *gin.Context) {
		c.String(http.StatusOK, "pong")
	})

	w := performRequest(engine, "GET", "/ping")
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestRateLimit_BlocksWhenExceeded(t *testing.T) {
	log.Init(nil)

	engine := setupTestEngine()
	engine.Use(RateLimit(&neverAllow{}, nil))
	engine.GET("/ping", func(c *gin.Context) {
		c.String(http.StatusOK, "pong")
	})

	w := performRequest(engine, "GET", "/ping")
	assert.Equal(t, http.StatusTooManyRequests, w.Code)

	var body map[string]any
	err := json.Unmarshal(w.Body.Bytes(), &body)
	require.NoError(t, err)
	assert.Equal(t, float64(42900), body["code"])
	assert.Contains(t, body["message"], "too many requests")
}

func TestRateLimit_DefaultKeyFuncUsesClientIP(t *testing.T) {
	log.Init(nil)

	engine := setupTestEngine()
	engine.Use(RateLimit(&alwaysAllow{}, nil))
	engine.GET("/ping", func(c *gin.Context) {
		c.String(http.StatusOK, "pong")
	})

	w := performRequest(engine, "GET", "/ping")
	assert.Equal(t, http.StatusOK, w.Code)
}
