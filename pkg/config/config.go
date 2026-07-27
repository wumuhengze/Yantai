// Package config provides configuration loading for the Yantai framework.
//
// This is a Tier 0 package — it must not import any other Yantai package.
// Configuration is read from YAML/JSON files and environment variables via viper.
package config

import (
	"fmt"
	"strings"

	"github.com/spf13/viper"
)

// ---------------------------------------------------------------------------
// Config structs
// ---------------------------------------------------------------------------

// Config is the root configuration structure for the Yantai framework.
type Config struct {
	Server ServerConfig `mapstructure:"server"`
	Log    LogConfig    `mapstructure:"log"`
	DB     DBConfig     `mapstructure:"db"`
	Cache  CacheConfig  `mapstructure:"cache"`
	Auth   AuthConfig   `mapstructure:"auth"`
}

// ServerConfig holds HTTP server settings.
type ServerConfig struct {
	Port            int `mapstructure:"port"`             // default 8080
	ReadTimeout     int `mapstructure:"read_timeout"`     // seconds, default 30
	WriteTimeout    int `mapstructure:"write_timeout"`    // seconds, default 30
	ShutdownTimeout int `mapstructure:"shutdown_timeout"` // seconds, default 10
	MaxHeaderBytes  int `mapstructure:"max_header_bytes"` // default 1MB (1048576)
}

// LogConfig holds logging configuration.
type LogConfig struct {
	Level         string            `mapstructure:"level"`          // default "info"
	Format        string            `mapstructure:"format"`         // default "json"
	Outputs       []string          `mapstructure:"outputs"`        // default ["stdout"]
	File          LogFileConfig     `mapstructure:"file"`
	Development   bool              `mapstructure:"development"`
	InitialFields map[string]any    `mapstructure:"initial_fields"`
}

// LogFileConfig holds file logging settings.
type LogFileConfig struct {
	Path       string `mapstructure:"path"`         // default "logs/app.log"
	MaxSize    int    `mapstructure:"max_size"`     // MB, default 100
	MaxBackups int    `mapstructure:"max_backups"`  // default 30
	MaxAge     int    `mapstructure:"max_age"`      // days, default 30
	Compress   bool   `mapstructure:"compress"`     // default true
	LocalTime  bool   `mapstructure:"local_time"`
}

// DBConfig holds database connection settings.
type DBConfig struct {
	Driver          string `mapstructure:"driver"`             // "mysql" | "postgres" | "sqlite"
	DSN             string `mapstructure:"dsn"`
	MaxOpenConns    int    `mapstructure:"max_open_conns"`     // default 25
	MaxIdleConns    int    `mapstructure:"max_idle_conns"`     // default 10
	ConnMaxLifetime int    `mapstructure:"conn_max_lifetime"`  // seconds, default 300
	SlowThreshold   int    `mapstructure:"slow_threshold"`     // ms, default 200
	LogLevel        int    `mapstructure:"log_level"`          // 1=Silent 2=Error 3=Warn 4=Info, default 4
}

// CacheConfig holds cache configuration.
type CacheConfig struct {
	Type     string `mapstructure:"type"`       // "redis" | "memory", default "memory"
	Addr     string `mapstructure:"addr"`       // default "localhost:6379"
	Password string `mapstructure:"password"`
	DB       int    `mapstructure:"db"`         // default 0
	PoolSize int    `mapstructure:"pool_size"`  // default 10
}

// AuthConfig holds authentication/JWT configuration.
type AuthConfig struct {
	Secret     string `mapstructure:"secret"`
	Expiration int    `mapstructure:"expiration"` // seconds, default 7200
	Issuer     string `mapstructure:"issuer"`     // default "yantai"
}

// ---------------------------------------------------------------------------
// Defaults
// ---------------------------------------------------------------------------

func setDefaults(v *viper.Viper) {
	// Server defaults
	v.SetDefault("server.port", 8080)
	v.SetDefault("server.read_timeout", 30)
	v.SetDefault("server.write_timeout", 30)
	v.SetDefault("server.shutdown_timeout", 10)
	v.SetDefault("server.max_header_bytes", 1048576)

	// Log defaults
	v.SetDefault("log.level", "info")
	v.SetDefault("log.format", "json")
	v.SetDefault("log.outputs", []string{"stdout"})
	v.SetDefault("log.file.path", "logs/app.log")
	v.SetDefault("log.file.max_size", 100)
	v.SetDefault("log.file.max_backups", 30)
	v.SetDefault("log.file.max_age", 30)
	v.SetDefault("log.file.compress", true)
	v.SetDefault("log.file.local_time", false)
	v.SetDefault("log.development", false)
	v.SetDefault("log.initial_fields", map[string]any{})

	// DB defaults
	v.SetDefault("db.driver", "mysql")
	v.SetDefault("db.dsn", "")
	v.SetDefault("db.max_open_conns", 25)
	v.SetDefault("db.max_idle_conns", 10)
	v.SetDefault("db.conn_max_lifetime", 300)
	v.SetDefault("db.slow_threshold", 200)
	v.SetDefault("db.log_level", 4)

	// Cache defaults
	v.SetDefault("cache.type", "memory")
	v.SetDefault("cache.addr", "localhost:6379")
	v.SetDefault("cache.password", "")
	v.SetDefault("cache.db", 0)
	v.SetDefault("cache.pool_size", 10)

	// Auth defaults
	v.SetDefault("auth.secret", "")
	v.SetDefault("auth.expiration", 7200)
	v.SetDefault("auth.issuer", "yantai")
}

// ---------------------------------------------------------------------------
// Load functions
// ---------------------------------------------------------------------------

// Load reads configuration from config file (config.yaml, config.yml, config.json)
// in the current directory or ./config/. Environment variables with the "APP_" prefix
// override file values. The config file is optional — if not found, defaults are used.
//
// Env var mapping example: APP_SERVER_PORT → server.port
func Load() (*Config, error) {
	v := viper.New()

	// Set environment variable prefix and auto mapping
	v.SetEnvPrefix("APP")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()

	// Config file setup
	v.SetConfigName("config")
	v.SetConfigType("yaml")
	v.AddConfigPath(".")
	v.AddConfigPath("./config")

	// Apply defaults
	setDefaults(v)

	// Attempt to read config file — it's optional
	if err := v.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, fmt.Errorf("config: read config: %w", err)
		}
		// Config file not found is acceptable; continue with defaults + env vars
	}

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("config: unmarshal: %w", err)
	}

	return &cfg, nil
}

// MustLoad calls Load and panics on error.
func MustLoad() *Config {
	cfg, err := Load()
	if err != nil {
		panic(fmt.Sprintf("config: %v", err))
	}
	return cfg
}
