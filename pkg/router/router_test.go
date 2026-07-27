package router

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ---------------------------------------------------------------------------
// Router construction
// ---------------------------------------------------------------------------

func TestNew(t *testing.T) {
	r := New()
	require.NotNil(t, r)
	require.NotNil(t, r.engine)
	assert.NotNil(t, r.Engine())
	assert.NotNil(t, r.Handler())
}

// ---------------------------------------------------------------------------
// HTTP method shortcuts
// ---------------------------------------------------------------------------

func TestRouterGET(t *testing.T) {
	r := New()
	r.GET("/test", func(c *gin.Context) {
		c.String(http.StatusOK, "ok")
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	w := httptest.NewRecorder()
	r.engine.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, "ok", w.Body.String())
}

func TestRouterPOST(t *testing.T) {
	r := New()
	r.POST("/test", func(c *gin.Context) {
		c.String(http.StatusOK, "created")
	})

	req := httptest.NewRequest(http.MethodPost, "/test", nil)
	w := httptest.NewRecorder()
	r.engine.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestRouterPUT(t *testing.T) {
	r := New()
	r.PUT("/test", func(c *gin.Context) {
		c.String(http.StatusOK, "updated")
	})

	req := httptest.NewRequest(http.MethodPut, "/test", nil)
	w := httptest.NewRecorder()
	r.engine.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestRouterDELETE(t *testing.T) {
	r := New()
	r.DELETE("/test", func(c *gin.Context) {
		c.String(http.StatusOK, "deleted")
	})

	req := httptest.NewRequest(http.MethodDelete, "/test", nil)
	w := httptest.NewRecorder()
	r.engine.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestRouterPATCH(t *testing.T) {
	r := New()
	r.PATCH("/test", func(c *gin.Context) {
		c.String(http.StatusOK, "patched")
	})

	req := httptest.NewRequest(http.MethodPatch, "/test", nil)
	w := httptest.NewRecorder()
	r.engine.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
}

// ---------------------------------------------------------------------------
// Global middleware
// ---------------------------------------------------------------------------

func TestRouterUse(t *testing.T) {
	r := New()
	var order []string
	r.Use(func(c *gin.Context) {
		order = append(order, "mw1")
		c.Next()
	})
	r.Use(func(c *gin.Context) {
		order = append(order, "mw2")
		c.Next()
	})
	r.GET("/test", func(c *gin.Context) {
		order = append(order, "handler")
		c.String(http.StatusOK, "ok")
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	w := httptest.NewRecorder()
	r.engine.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, []string{"mw1", "mw2", "handler"}, order)
}

// ---------------------------------------------------------------------------
// RouterGroup
// ---------------------------------------------------------------------------

func TestRouterGroup(t *testing.T) {
	r := New()
	g := r.Group("/api")
	require.NotNil(t, g)

	g.GET("/ping", func(c *gin.Context) {
		c.String(http.StatusOK, "pong")
	})

	req := httptest.NewRequest(http.MethodGet, "/api/ping", nil)
	w := httptest.NewRecorder()
	r.engine.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, "pong", w.Body.String())
}

func TestRouterGroupWithMiddleware(t *testing.T) {
	r := New()
	var called bool
	g := r.Group("/admin", func(c *gin.Context) {
		called = true
		c.Next()
	})
	g.GET("/dashboard", func(c *gin.Context) {
		c.String(http.StatusOK, "dashboard")
	})

	req := httptest.NewRequest(http.MethodGet, "/admin/dashboard", nil)
	w := httptest.NewRecorder()
	r.engine.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
	assert.True(t, called)
}

func TestRouterGroupMethods(t *testing.T) {
	r := New()
	g := r.Group("/resource")

	tests := []struct {
		method  string
		handler func(path string, handler gin.HandlerFunc)
	}{
		{"GET", g.GET},
		{"POST", g.POST},
		{"PUT", g.PUT},
		{"DELETE", g.DELETE},
		{"PATCH", g.PATCH},
	}

	for _, tt := range tests {
		tt.handler("/test", func(c *gin.Context) {
			c.String(http.StatusOK, tt.method)
		})

		req := httptest.NewRequest(tt.method, "/resource/test", nil)
		w := httptest.NewRecorder()
		r.engine.ServeHTTP(w, req)
		assert.Equal(t, http.StatusOK, w.Code)
		assert.Equal(t, tt.method, w.Body.String())
	}
}

func TestRouterGroupUse(t *testing.T) {
	r := New()
	var called bool
	g := r.Group("/api")
	g.Use(func(c *gin.Context) {
		called = true
		c.Next()
	})
	g.GET("/items", func(c *gin.Context) {
		c.String(http.StatusOK, "items")
	})

	req := httptest.NewRequest(http.MethodGet, "/api/items", nil)
	w := httptest.NewRecorder()
	r.engine.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
	assert.True(t, called)
}

// ---------------------------------------------------------------------------
// Engine / Handler accessors
// ---------------------------------------------------------------------------

func TestRouterEngineAndHandler(t *testing.T) {
	r := New()
	e := r.Engine()
	h := r.Handler()
	assert.Equal(t, e, h)

	// Verify both serve correctly.
	e.GET("/ping", func(c *gin.Context) {
		c.String(http.StatusOK, "pong")
	})
	req := httptest.NewRequest(http.MethodGet, "/ping", nil)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
}

// ---------------------------------------------------------------------------
// Bind — success
// ---------------------------------------------------------------------------

func TestBindValid(t *testing.T) {
	r := New()
	r.POST("/bind", func(c *gin.Context) {
		var req struct {
			Name string `json:"name" validate:"required"`
			Age  int    `json:"age" validate:"gte=0"`
		}
		if err := Bind(c, &req); err != nil {
			return
		}
		c.String(http.StatusOK, "ok")
	})

	body := `{"name":"John","age":30}`
	req := httptest.NewRequest(http.MethodPost, "/bind", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.engine.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, "ok", w.Body.String())
}

// ---------------------------------------------------------------------------
// Bind — invalid JSON
// ---------------------------------------------------------------------------

func TestBindInvalidJSON(t *testing.T) {
	r := New()
	r.POST("/bind", func(c *gin.Context) {
		var req struct {
			Name string `json:"name"`
		}
		if err := Bind(c, &req); err != nil {
			return
		}
		c.String(http.StatusOK, "ok")
	})

	body := `{invalid json}`
	req := httptest.NewRequest(http.MethodPost, "/bind", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.engine.ServeHTTP(w, req)
	assert.Equal(t, http.StatusBadRequest, w.Code)

	// Verify error response body.
	var resp struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	}
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	assert.Equal(t, 40000, resp.Code)
	assert.Contains(t, resp.Message, "invalid request body")
}

// ---------------------------------------------------------------------------
// Bind — validation failure
// ---------------------------------------------------------------------------

func TestBindValidationError(t *testing.T) {
	r := New()
	r.POST("/bind", func(c *gin.Context) {
		var req struct {
			Name  string `json:"name" validate:"required"`
			Email string `json:"email" validate:"email"`
		}
		if err := Bind(c, &req); err != nil {
			return
		}
		c.String(http.StatusOK, "ok")
	})

	body := `{"name":"","email":"not-an-email"}`
	req := httptest.NewRequest(http.MethodPost, "/bind", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.engine.ServeHTTP(w, req)
	assert.Equal(t, http.StatusBadRequest, w.Code)

	// Verify error response body has validation details.
	// Use a local type mirroring errors.FieldError to avoid import cycle.
	type fieldErr struct {
		Field   string `json:"field"`
		Message string `json:"message"`
	}
	var resp2 struct {
		Code    int        `json:"code"`
		Message string     `json:"message"`
		Details []fieldErr `json:"details"`
	}
	err := json.Unmarshal(w.Body.Bytes(), &resp2)
	require.NoError(t, err)
	assert.Equal(t, 40000, resp2.Code)
	assert.Equal(t, "validation failed", resp2.Message)
	assert.Len(t, resp2.Details, 2)

	// Use a set for order-independent field checking.
	fieldMap := make(map[string]string)
	for _, d := range resp2.Details {
		fieldMap[d.Field] = d.Message
	}
	assert.Equal(t, "This field is required", fieldMap["Name"])
	assert.Equal(t, "Must be a valid email address", fieldMap["Email"])
}

// Test default middleware is installed by checking that a panic is recovered.
func TestDefaultMiddlewareRecovery(t *testing.T) {
	r := New()
	r.GET("/panic", func(c *gin.Context) {
		panic("test panic")
	})

	req := httptest.NewRequest(http.MethodGet, "/panic", nil)
	w := httptest.NewRecorder()
	r.engine.ServeHTTP(w, req)
	assert.Equal(t, http.StatusInternalServerError, w.Code)

	var resp struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	}
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	assert.Equal(t, 50000, resp.Code)
}

// Test that RequestID header is set by default middleware.
func TestDefaultMiddlewareRequestID(t *testing.T) {
	r := New()
	r.GET("/test", func(c *gin.Context) {
		c.String(http.StatusOK, "ok")
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	w := httptest.NewRecorder()
	r.engine.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
	assert.NotEmpty(t, w.Header().Get("X-Request-ID"))
}

// Test that Logger middleware does not crash on a simple request.
func TestDefaultMiddlewareLogger(t *testing.T) {
	r := New()
	r.GET("/health", func(c *gin.Context) {
		c.String(http.StatusOK, "ok")
	})

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	w := httptest.NewRecorder()
	r.engine.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
}

// Test Bind returns the raw error for caller inspection.
func TestBindReturnsError(t *testing.T) {
	r := New()
	r.POST("/bind", func(c *gin.Context) {
		var req struct {
			Name string `json:"name" validate:"required"`
		}
		err := Bind(c, &req)
		if err != nil {
			// We know Bind already wrote the response.
			// This just verifies err is non-nil.
			return
		}
		c.String(http.StatusOK, "unexpected")
	})

	body := `{"name":""}`
	req := httptest.NewRequest(http.MethodPost, "/bind", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.engine.ServeHTTP(w, req)
	assert.Equal(t, http.StatusBadRequest, w.Code)
}

// errorsFieldError mirrors errors.FieldError for JSON unmarshalling in tests.
type errorsFieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}
