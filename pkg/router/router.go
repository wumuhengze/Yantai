// Package router provides a thin wrapper around gin.Engine with convenience
// methods for route registration, grouping, and automatic request binding.
package router

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/wumuhengze/Yantai/pkg/middleware"
)

// Router wraps a gin.Engine with default middleware and convenience methods.
type Router struct {
	engine *gin.Engine
}

// New creates a Router with Gin set to release mode and default middleware
// (Recovery, RequestID, Logger) installed globally.
func New() *Router {
	gin.SetMode(gin.ReleaseMode)
	engine := gin.New()
	r := &Router{engine: engine}
	r.Use(middleware.Recovery(), middleware.RequestID(), middleware.Logger())
	return r
}

// Group creates a route group with optional middleware attached.
func (r *Router) Group(path string, handlers ...gin.HandlerFunc) *RouterGroup {
	return &RouterGroup{group: r.engine.Group(path, handlers...)}
}

// Use adds global middleware to the router.
func (r *Router) Use(handlers ...gin.HandlerFunc) {
	r.engine.Use(handlers...)
}

// GET registers a handler for the GET method.
func (r *Router) GET(path string, handler gin.HandlerFunc) {
	r.engine.GET(path, handler)
}

// POST registers a handler for the POST method.
func (r *Router) POST(path string, handler gin.HandlerFunc) {
	r.engine.POST(path, handler)
}

// PUT registers a handler for the PUT method.
func (r *Router) PUT(path string, handler gin.HandlerFunc) {
	r.engine.PUT(path, handler)
}

// DELETE registers a handler for the DELETE method.
func (r *Router) DELETE(path string, handler gin.HandlerFunc) {
	r.engine.DELETE(path, handler)
}

// PATCH registers a handler for the PATCH method.
func (r *Router) PATCH(path string, handler gin.HandlerFunc) {
	r.engine.PATCH(path, handler)
}

// Engine returns the underlying *gin.Engine for use with http.Server.
func (r *Router) Engine() *gin.Engine {
	return r.engine
}

// Handler returns the underlying *gin.Engine as an http.Handler.
func (r *Router) Handler() http.Handler {
	return r.engine
}

// RouterGroup wraps a gin.RouterGroup with the same convenience methods.
type RouterGroup struct {
	group *gin.RouterGroup
}

// GET registers a handler for the GET method on the group.
func (rg *RouterGroup) GET(path string, handler gin.HandlerFunc) {
	rg.group.GET(path, handler)
}

// POST registers a handler for the POST method on the group.
func (rg *RouterGroup) POST(path string, handler gin.HandlerFunc) {
	rg.group.POST(path, handler)
}

// PUT registers a handler for the PUT method on the group.
func (rg *RouterGroup) PUT(path string, handler gin.HandlerFunc) {
	rg.group.PUT(path, handler)
}

// DELETE registers a handler for the DELETE method on the group.
func (rg *RouterGroup) DELETE(path string, handler gin.HandlerFunc) {
	rg.group.DELETE(path, handler)
}

// PATCH registers a handler for the PATCH method on the group.
func (rg *RouterGroup) PATCH(path string, handler gin.HandlerFunc) {
	rg.group.PATCH(path, handler)
}

// Use adds middleware scoped to the route group.
func (rg *RouterGroup) Use(handlers ...gin.HandlerFunc) {
	rg.group.Use(handlers...)
}
