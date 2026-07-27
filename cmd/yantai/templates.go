// Package main provides CLI templates used by the scaffolding commands.
//
// All templates are defined as Go constants instead of embed.FS to keep
// the CLI self-contained and easy to modify.
package main

// ---------------------------------------------------------------------------
// Project-level templates
// ---------------------------------------------------------------------------

// mainGoTemplate is the entry point for a generated Yantai project.
const mainGoTemplate = `package main

import (
	"github.com/wumuhengze/Yantai"
	approuter "{{.Module}}/internal/router"
)

func main() {
	app, err := yantai.New()
	if err != nil {
		panic(err)
	}
	defer app.Shutdown(nil)

	// Register all routes (built-in + auto-registered from route files)
	approuter.SetupRoutes(app.Router())

	app.Run()
}
`

// goModTemplate is the go.mod for a generated project.
// {{.Module}} is replaced with the project module path.
const goModTemplate = `module {{.Module}}

go 1.26.4

require github.com/wumuhengze/Yantai v0.1.0
`

// configYamlTemplate is the default configuration file.
const configYamlTemplate = `server:
  port: 8080
log:
  level: info
  format: json
  outputs: [stdout]
db:
  driver: mysql
  dsn: ""
cache:
  type: memory
auth:
  secret: ""
  issuer: yantai
  expiration: 7200
`

// ---------------------------------------------------------------------------
// Router template
// ---------------------------------------------------------------------------

// routerGoTemplate is the main router file with built-in /pong route and
// auto-binding of routes registered by other files via Register() in init().
const routerGoTemplate = `package router

import (
	"github.com/gin-gonic/gin"

	"github.com/wumuhengze/Yantai/pkg/response"
	"github.com/wumuhengze/Yantai/pkg/router"
)

// RouteRegistrar is a function that registers routes on a router.
type RouteRegistrar func(r *router.Router)

var registrars []RouteRegistrar

// Register adds a route registrar to the auto-binding list.
// Call this in init() functions of route files to auto-register routes.
//
// Example (in user_route.go):
//
//	package router
//
//	func init() {
//	    Register(func(r *router.Router) {
//	        r.GET("/users", listUsers)
//	        r.POST("/users", createUser)
//	    })
//	}
func Register(fn RouteRegistrar) {
	registrars = append(registrars, fn)
}

// SetupRoutes registers all routes including the built-in /pong route
// and any routes auto-registered by other route files via Register().
func SetupRoutes(r *router.Router) {
	// Built-in route
	r.GET("/pong", func(c *gin.Context) {
		response.JSON(c.Writer, c.Request, gin.H{"pong": true})
	})

	// Auto-registered routes from other *_route.go files
	for _, reg := range registrars {
		reg(r)
	}
}
`

// ---------------------------------------------------------------------------
// Resource-level templates
// ---------------------------------------------------------------------------

// modelTemplate generates a GORM model for a resource.
// Values: {{.Name}} (Go type name), {{.Fields}} (repeated field block)
const modelTemplate = `package model

import "gorm.io/gorm"

type {{.Name}} struct {
	gorm.Model
{{.Fields}}
}
`

// modelFieldTemplate is used for each field inside the model struct.
// {{.Name}} is the PascalCase field name, {{.Type}} is the Go type,
// {{.JSONName}} is the json tag value.
const modelFieldTemplate = `	{{.Name}} {{.Type}} ` + "`" + `json:"{{.JSONName}}"` + "`"

// handlerTemplate generates an HTTP handler file for a resource.
const handlerTemplate = `package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/wumuhengze/Yantai/pkg/response"
	"{{.Module}}/internal/model"
	"{{.Module}}/internal/service"
)

type {{.Name}}Handler struct {
	svc *service.{{.Name}}Service
}

func New{{.Name}}Handler(svc *service.{{.Name}}Service) *{{.Name}}Handler {
	return &{{.Name}}Handler{svc: svc}
}

// List returns a paginated list of {{.NameLower}} resources.
func (h *{{.Name}}Handler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))

	items, total, err := h.svc.List(page, pageSize)
	if err != nil {
		response.Error(c.Writer, c.Request, err)
		return
	}
	response.Page(c.Writer, c.Request, items, total, page, pageSize)
}

// Get returns a single {{.NameLower}} resource by ID.
func (h *{{.Name}}Handler) Get(c *gin.Context) {
	id := c.Param("id")

	item, err := h.svc.Get(id)
	if err != nil {
		response.Error(c.Writer, c.Request, err)
		return
	}
	response.JSON(c.Writer, c.Request, item)
}

// Create creates a new {{.NameLower}} resource.
func (h *{{.Name}}Handler) Create(c *gin.Context) {
	var req model.{{.Name}}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c.Writer, c.Request, err)
		return
	}

	if err := h.svc.Create(&req); err != nil {
		response.Error(c.Writer, c.Request, err)
		return
	}
	response.JSON(c.Writer, c.Request, req)
}

// Update updates an existing {{.NameLower}} resource.
func (h *{{.Name}}Handler) Update(c *gin.Context) {
	id := c.Param("id")

	var req map[string]interface{}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c.Writer, c.Request, err)
		return
	}

	if err := h.svc.Update(id, req); err != nil {
		response.Error(c.Writer, c.Request, err)
		return
	}
	response.JSON(c.Writer, c.Request, gin.H{"updated": true})
}

// Delete removes a {{.NameLower}} resource by ID.
func (h *{{.Name}}Handler) Delete(c *gin.Context) {
	id := c.Param("id")

	if err := h.svc.Delete(id); err != nil {
		response.Error(c.Writer, c.Request, err)
		return
	}
	response.JSON(c.Writer, c.Request, gin.H{"deleted": true})
}
`

// serviceTemplate generates a CRUD service file for a resource.
const serviceTemplate = `package service

import (
	"gorm.io/gorm"
	"{{.Module}}/internal/model"
)

type {{.Name}}Service struct {
	db *gorm.DB
}

func New{{.Name}}Service(db *gorm.DB) *{{.Name}}Service {
	return &{{.Name}}Service{db: db}
}

// List returns a paginated list of {{.NameLower}} resources.
func (s *{{.Name}}Service) List(page, pageSize int) ([]model.{{.Name}}, int64, error) {
	var items []model.{{.Name}}
	var total int64

	s.db.Model(&model.{{.Name}}{}).Count(&total)
	offset := (page - 1) * pageSize
	if err := s.db.Offset(offset).Limit(pageSize).Find(&items).Error; err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

// Get retrieves a single {{.NameLower}} resource by ID.
func (s *{{.Name}}Service) Get(id string) (*model.{{.Name}}, error) {
	var item model.{{.Name}}
	if err := s.db.First(&item, id).Error; err != nil {
		return nil, err
	}
	return &item, nil
}

// Create persists a new {{.NameLower}} resource.
func (s *{{.Name}}Service) Create(item *model.{{.Name}}) error {
	return s.db.Create(item).Error
}

// Update applies partial updates to a {{.NameLower}} resource.
func (s *{{.Name}}Service) Update(id string, data map[string]interface{}) error {
	return s.db.Model(&model.{{.Name}}{}).Where("id = ?", id).Updates(data).Error
}

// Delete removes a {{.NameLower}} resource by ID (soft-delete with GORM).
func (s *{{.Name}}Service) Delete(id string) error {
	return s.db.Delete(&model.{{.Name}}{}, id).Error
}
`

// migrationUpTemplate is the "up" SQL migration template for a resource.
// {{.TableName}} is the pluralized table name.
const migrationUpTemplate = `CREATE TABLE {{.TableName}} (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    {{.SQLColumns}}
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    deleted_at DATETIME
);
`

const migrationColumnTemplate = `{{.ColumnName}} {{.SQLType}} {{if .SQLDefault}}DEFAULT {{.SQLDefault}}{{else}}NOT NULL{{end}},`

// ---------------------------------------------------------------------------
// Migration-level templates
// ---------------------------------------------------------------------------

// migrationUpSQL is a blank "up" migration template.
const migrationUpSQL = `-- Migration: {{.Name}}
-- Date: {{.Timestamp}}

`

// migrationDownSQL is a blank "down" migration template.
const migrationDownSQL = `-- Rollback: {{.Name}}
-- Date: {{.Timestamp}}

`
