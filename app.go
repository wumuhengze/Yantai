// Package yantai is the aggregate root of the Yantai web framework.
//
// It orchestrates initialization order, lifecycle management (startup /
// graceful shutdown), and provides accessors for all framework components.
//
// Typical usage:
//
//	app, err := yantai.New(
//	    yantai.WithDB(),
//	    yantai.WithCache(),
//	    yantai.WithAuth(),
//	)
//	if err != nil {
//	    panic(err)
//	}
//	defer app.Shutdown(context.Background())
//
//	app.Router().GET("/hello", func(c *gin.Context) {
//	    response.JSON(c.Writer, c.Request, gin.H{"msg": "hello"})
//	})
//
//	app.Run()
package yantai

import (
	"context"
	"fmt"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/wumuhengze/Yantai/pkg/auth"
	"github.com/wumuhengze/Yantai/pkg/cache"
	"github.com/wumuhengze/Yantai/pkg/config"
	"github.com/wumuhengze/Yantai/pkg/db"
	"github.com/wumuhengze/Yantai/pkg/log"
	"github.com/wumuhengze/Yantai/pkg/otel"
	"github.com/wumuhengze/Yantai/pkg/router"
	"github.com/wumuhengze/Yantai/pkg/server"
)

// App is the application aggregate root. It owns the lifecycle of all
// framework components and exposes them via accessor methods.
type App struct {
	cfg   *config.Config
	rtr   *router.Router
	srv   *server.Server
	db    *gorm.DB     // nil when WithDB is not used
	cch   cache.Cache  // nil when WithCache is not used
}

// Option is a functional option for New().
// Returning an error short-circuits the constructor.
type Option func(*App) error

// ---------------------------------------------------------------------------
// Constructor
// ---------------------------------------------------------------------------

// New creates an App from config and options.
//
// Initialization order:
//  1. Load configuration (via config.Load or config.MustLoad)
//  2. Initialize logger (log.MustInit)
//  3. Apply options (WithDB, WithCache, WithAuth, etc.)
//  4. Create router (with default middleware) and HTTP server
//
// Options that enable infrastructure (WithDB, WithCache) run in the order
// they are provided and return the first error encountered.
func New(opts ...Option) (*App, error) {
	// Phase 1 �?config
	cfg, err := config.Load()
	if err != nil {
		return nil, fmt.Errorf("yantai: %w", err)
	}

	// Phase 2 — log (must be first so packages below can log)
	log.MustInit(toLogConfig(cfg.Log))

	// Phase 2b — observability (tracing + metrics)
	if err := otel.Init(nil); err != nil {
		return nil, fmt.Errorf("yantai: otel: %w", err)
	}

	log.Info("yantai initializing",
		zap.Int("port", cfg.Server.Port),
		zap.String("log_level", cfg.Log.Level),
	)

	// Phase 3 �?options
	app := &App{cfg: cfg}
	for i, opt := range opts {
		if opt == nil {
			continue
		}
		if err := opt(app); err != nil {
			return nil, fmt.Errorf("yantai: option %d: %w", i, err)
		}
	}

	// Phase 4 �?router + server
	app.rtr = router.New()

	// Register built-in health and metrics endpoints.
	if app.db == nil {
		app.rtr.GET("/health", gin.WrapH(server.HealthHandler()))
		app.rtr.GET("/ready", gin.WrapH(server.HealthHandler()))
	}
	app.rtr.GET("/metrics", gin.WrapH(otel.MetricsHandler()))

	app.srv = server.New(app.rtr.Handler(), cfg.Server)
	return app, nil
}

// MustNew is like New but panics on error.
func MustNew(opts ...Option) *App {
	app, err := New(opts...)
	if err != nil {
		panic("yantai: " + err.Error())
	}
	return app
}

// ---------------------------------------------------------------------------
// Lifecycle
// ---------------------------------------------------------------------------

// Run starts the HTTP server and blocks until a shutdown signal is received
// (SIGINT / SIGTERM). It performs a graceful shutdown before returning.
func (a *App) Run() error {
	return a.srv.Run()
}

// Shutdown gracefully stops the HTTP server and releases resources.
// Call this from a defer in main, or before replacing the App in tests.
func (a *App) Shutdown(ctx context.Context) error {
	// Close database connection pool
	if a.db != nil {
		if sqlDB, err := a.db.DB(); err == nil {
			sqlDB.Close()
		}
	}

	// Sync logger buffers
	log.Reset()

	// Shutdown OpenTelemetry
	if err := otel.Shutdown(ctx); err != nil {
		log.Error("otel shutdown", zap.Error(err))
	}

	// Shutdown HTTP server
	return a.srv.Shutdown(ctx)
}

// ---------------------------------------------------------------------------
// Options
// ---------------------------------------------------------------------------

// WithDB enables database connectivity. The connection is opened during
// New() and closed during Shutdown().
//
// The DSN defaults to an empty string; you must either set it via config
// file or the DSN environment variable (APP_DB_DSN).
func WithDB() Option {
	return func(a *App) error {
		log.Info("initializing database",
			zap.String("driver", a.cfg.DB.Driver),
		)

		var err error
		a.db, err = db.Init(toDBConfig(a.cfg.DB))
		if err != nil {
			return fmt.Errorf("db: %w", err)
		}
		return nil
	}
}

// WithCache enables the cache layer. Uses the configured backend
// ("redis" or "memory", default: "memory").
func WithCache() Option {
	return func(a *App) error {
		log.Info("initializing cache",
			zap.String("type", a.cfg.Cache.Type),
		)

		var err error
		a.cch, err = cache.Init(toCacheConfig(a.cfg.Cache))
		if err != nil {
			return fmt.Errorf("cache: %w", err)
		}
		return nil
	}
}

// WithAuth initializes the JWT signing key. Required before using
// auth.GenerateToken / auth.ParseToken.
func WithAuth() Option {
	return func(a *App) error {
		log.Info("initializing auth",
			zap.String("issuer", a.cfg.Auth.Issuer),
		)
		auth.Init(toAuthConfig(a.cfg.Auth))
		return nil
	}
}

// ---------------------------------------------------------------------------
// Accessors
// ---------------------------------------------------------------------------

// Router returns the framework's router. Register routes on it before
// calling Run().
func (a *App) Router() *router.Router { return a.rtr }

// Config returns the loaded configuration.
func (a *App) Config() *config.Config { return a.cfg }

// DB returns the GORM database handle. Panics if WithDB was not used.
func (a *App) DB() *gorm.DB {
	if a.db == nil {
		panic("yantai: DB not initialized �?use yantai.WithDB()")
	}
	return a.db
}

// Cache returns the cache backend. Panics if WithCache was not used.
func (a *App) Cache() cache.Cache {
	if a.cch == nil {
		panic("yantai: Cache not initialized �?use yantai.WithCache()")
	}
	return a.cch
}

// ---------------------------------------------------------------------------
// Type conversion helpers
// ---------------------------------------------------------------------------

func toLogConfig(cfg config.LogConfig) *log.Config {
	return &log.Config{
		Level:       cfg.Level,
		Format:      cfg.Format,
		Outputs:     cfg.Outputs,
		Development: cfg.Development,
		File: log.FileConfig{
			Path:       cfg.File.Path,
			MaxSize:    cfg.File.MaxSize,
			MaxBackups: cfg.File.MaxBackups,
			MaxAge:     cfg.File.MaxAge,
			Compress:   cfg.File.Compress,
			LocalTime:  cfg.File.LocalTime,
		},
		InitialFields: cfg.InitialFields,
	}
}

func toDBConfig(cfg config.DBConfig) *db.Config {
	return &db.Config{
		Driver:          cfg.Driver,
		DSN:             cfg.DSN,
		MaxOpenConns:    cfg.MaxOpenConns,
		MaxIdleConns:    cfg.MaxIdleConns,
		ConnMaxLifetime: cfg.ConnMaxLifetime,
		SlowThreshold:   cfg.SlowThreshold,
		LogLevel:        cfg.LogLevel,
	}
}

func toCacheConfig(cfg config.CacheConfig) *cache.Config {
	return &cache.Config{
		Type:     cfg.Type,
		Addr:     cfg.Addr,
		Password: cfg.Password,
		DB:       cfg.DB,
		PoolSize: cfg.PoolSize,
	}
}

func toAuthConfig(cfg config.AuthConfig) *auth.Config {
	return &auth.Config{
		Secret:     cfg.Secret,
		Expiration: cfg.Expiration,
		Issuer:     cfg.Issuer,
	}
}
