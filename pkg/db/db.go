// Package db wraps GORM for connection lifecycle and observability.
//
// It configures connection pooling, slow-query logging via the framework's
// log package, and driver selection. It does NOT wrap GORM query methods 鈥?// users call db.DB().Where(...).Find(...) directly.
package db

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/wumuhengze/Yantai/pkg/log"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	// Register supported database drivers.
	"gorm.io/driver/mysql"
	"gorm.io/driver/postgres"
	"gorm.io/driver/sqlite"
)

// Config holds the database connection configuration.
// All fields carry mapstructure tags for direct viper unmarshaling.
type Config struct {
	Driver          string `mapstructure:"driver"`           // "mysql" | "postgres" | "sqlite"
	DSN             string `mapstructure:"dsn"`              // data source name / connection string
	MaxOpenConns    int    `mapstructure:"max_open_conns"`    // default 25
	MaxIdleConns    int    `mapstructure:"max_idle_conns"`    // default 10
	ConnMaxLifetime int    `mapstructure:"conn_max_lifetime"` // seconds, default 300
	SlowThreshold   int    `mapstructure:"slow_threshold"`    // milliseconds, default 200
	LogLevel        int    `mapstructure:"log_level"`         // 1=Silent 2=Error 3=Warn 4=Info, default 4
}

// DefaultConfig returns a Config populated with sensible defaults.
func DefaultConfig() *Config {
	return &Config{
		MaxOpenConns:    25,
		MaxIdleConns:    10,
		ConnMaxLifetime: 300,
		SlowThreshold:   200,
		LogLevel:        4, // Info
	}
}

// ---------------------------------------------------------------------------
// GORM logger adapter 鈥?routes GORM log output through the framework's log
// package with structured zap fields.
// ---------------------------------------------------------------------------

type gormLogger struct {
	logLevel      logger.LogLevel
	slowThreshold time.Duration
}

// LogMode returns a new logger with the given log level. GORM calls this to
// change the log level mid-lifecycle (e.g. during a transaction).
func (l *gormLogger) LogMode(level logger.LogLevel) logger.Interface {
	nl := *l
	nl.logLevel = level
	return &nl
}

// Info logs a message at GORM's Info level.
func (l *gormLogger) Info(_ context.Context, msg string, data ...interface{}) {
	if l.logLevel >= logger.Info {
		log.L().Info(fmt.Sprintf(msg, data...))
	}
}

// Warn logs a message at GORM's Warn level.
func (l *gormLogger) Warn(_ context.Context, msg string, data ...interface{}) {
	if l.logLevel >= logger.Warn {
		log.L().Warn(fmt.Sprintf(msg, data...))
	}
}

// Error logs a message at GORM's Error level.
func (l *gormLogger) Error(_ context.Context, msg string, data ...interface{}) {
	if l.logLevel >= logger.Error {
		log.L().Error(fmt.Sprintf(msg, data...))
	}
}

// Trace logs every SQL query. It is called by GORM after each query completes.
//
// Behaviour:
//   - If the query error is non-nil and is not gorm.ErrRecordNotFound, log at ERROR level.
//   - If the query exceeded SlowThreshold, log at WARN level with "[SLOW SQL]" prefix.
//   - Otherwise, log at INFO level when log level permits.
func (l *gormLogger) Trace(_ context.Context, begin time.Time, fc func() (sql string, rowsAffected int64), err error) {
	elapsed := time.Since(begin)
	sqlStr, rows := fc()
	elapsedMs := elapsed.Milliseconds()

	// Error queries (except record-not-found which is often expected).
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		log.L().Error("[SQL]",
			zap.String("sql", sqlStr),
			zap.Int64("rows", rows),
			zap.Int64("elapsed_ms", elapsedMs),
			zap.Error(err),
		)
		return
	}

	// Slow queries.
	if l.slowThreshold > 0 && elapsed >= l.slowThreshold {
		log.L().Warn("[SLOW SQL]",
			zap.Int64("elapsed_ms", elapsedMs),
			zap.String("sql", sqlStr),
			zap.Int64("rows", rows),
		)
		return
	}

	// Normal queries.
	if l.logLevel >= logger.Info {
		log.L().Info("[SQL]",
			zap.Int64("elapsed_ms", elapsedMs),
			zap.String("sql", sqlStr),
			zap.Int64("rows", rows),
		)
	}
}

// ---------------------------------------------------------------------------
// Initialization
// ---------------------------------------------------------------------------

// Init opens a database connection and returns a *gorm.DB.
// It configures the connection pool, slow-query threshold, and log level.
//
// Pass nil to cfg to use DefaultConfig().
func Init(cfg *Config) (*gorm.DB, error) {
	if cfg == nil {
		cfg = DefaultConfig()
	}

	dialector, err := openDialector(cfg.Driver, cfg.DSN)
	if err != nil {
		return nil, fmt.Errorf("db.Init: %w", err)
	}

	gormLog := &gormLogger{
		logLevel:      mapLogLevel(cfg.LogLevel),
		slowThreshold: time.Duration(cfg.SlowThreshold) * time.Millisecond,
	}

	db, err := gorm.Open(dialector, &gorm.Config{
		Logger: gormLog,
	})
	if err != nil {
		return nil, fmt.Errorf("db.Init: failed to open database: %w", err)
	}

	// Configure connection pool on the underlying *sql.DB.
	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("db.Init: failed to get underlying sql.DB: %w", err)
	}

	sqlDB.SetMaxOpenConns(cfg.MaxOpenConns)
	sqlDB.SetMaxIdleConns(cfg.MaxIdleConns)
	sqlDB.SetConnMaxLifetime(time.Duration(cfg.ConnMaxLifetime) * time.Second)

	return db, nil
}

// MustInit calls Init and panics on error. Useful in main() where a
// missing database connection is a fatal startup failure.
func MustInit(cfg *Config) *gorm.DB {
	db, err := Init(cfg)
	if err != nil {
		panic("db.MustInit: " + err.Error())
	}
	return db
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

// openDialector returns a gorm.Dialector for the given driver name.
func openDialector(driver, dsn string) (gorm.Dialector, error) {
	switch driver {
	case "mysql":
		return mysql.Open(dsn), nil
	case "postgres", "postgresql":
		return postgres.Open(dsn), nil
	case "sqlite", "sqlite3":
		return sqlite.Open(dsn), nil
	default:
		return nil, fmt.Errorf("unsupported driver %q (want mysql, postgres, or sqlite)", driver)
	}
}

// mapLogLevel converts the Config.LogLevel integer to a GORM logger.LogLevel.
func mapLogLevel(level int) logger.LogLevel {
	switch level {
	case 1:
		return logger.Silent
	case 2:
		return logger.Error
	case 3:
		return logger.Warn
	case 4:
		return logger.Info
	default:
		return logger.Info
	}
}

// ---------------------------------------------------------------------------
// Compile-time interface check
// ---------------------------------------------------------------------------

var _ logger.Interface = (*gormLogger)(nil)
