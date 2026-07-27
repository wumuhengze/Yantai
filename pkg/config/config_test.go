package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDefaults(t *testing.T) {
	// Run in a temporary directory so no real config file is found
	origDir, err := os.Getwd()
	require.NoError(t, err)
	tmpDir := t.TempDir()
	require.NoError(t, os.Chdir(tmpDir))
	defer func() { _ = os.Chdir(origDir) }()

	cfg, err := Load()
	require.NoError(t, err)
	require.NotNil(t, cfg)

	// Server defaults
	assert.Equal(t, 8080, cfg.Server.Port)
	assert.Equal(t, 30, cfg.Server.ReadTimeout)
	assert.Equal(t, 30, cfg.Server.WriteTimeout)
	assert.Equal(t, 10, cfg.Server.ShutdownTimeout)
	assert.Equal(t, 1048576, cfg.Server.MaxHeaderBytes)

	// Log defaults
	assert.Equal(t, "info", cfg.Log.Level)
	assert.Equal(t, "json", cfg.Log.Format)
	assert.Equal(t, []string{"stdout"}, cfg.Log.Outputs)
	assert.False(t, cfg.Log.Development)
	assert.Equal(t, "logs/app.log", cfg.Log.File.Path)
	assert.Equal(t, 100, cfg.Log.File.MaxSize)
	assert.Equal(t, 30, cfg.Log.File.MaxBackups)
	assert.Equal(t, 30, cfg.Log.File.MaxAge)
	assert.True(t, cfg.Log.File.Compress)
	assert.False(t, cfg.Log.File.LocalTime)

	// DB defaults
	assert.Equal(t, "mysql", cfg.DB.Driver)
	assert.Empty(t, cfg.DB.DSN)
	assert.Equal(t, 25, cfg.DB.MaxOpenConns)
	assert.Equal(t, 10, cfg.DB.MaxIdleConns)
	assert.Equal(t, 300, cfg.DB.ConnMaxLifetime)
	assert.Equal(t, 200, cfg.DB.SlowThreshold)
	assert.Equal(t, 4, cfg.DB.LogLevel)

	// Cache defaults
	assert.Equal(t, "memory", cfg.Cache.Type)
	assert.Equal(t, "localhost:6379", cfg.Cache.Addr)
	assert.Empty(t, cfg.Cache.Password)
	assert.Equal(t, 0, cfg.Cache.DB)
	assert.Equal(t, 10, cfg.Cache.PoolSize)

	// Auth defaults
	assert.Empty(t, cfg.Auth.Secret)
	assert.Equal(t, 7200, cfg.Auth.Expiration)
	assert.Equal(t, "yantai", cfg.Auth.Issuer)
}

func TestLoadFromFile(t *testing.T) {
	origDir, err := os.Getwd()
	require.NoError(t, err)
	tmpDir := t.TempDir()
	require.NoError(t, os.Chdir(tmpDir))
	defer func() { _ = os.Chdir(origDir) }()

	// Write a YAML config file
	yamlContent := []byte(`
server:
  port: 9090
  read_timeout: 15
  write_timeout: 20

log:
  level: debug
  format: console
  outputs:
    - stdout
    - file
  file:
    path: /var/log/app.log
    max_size: 200
    max_backups: 10
    max_age: 7
    compress: false
    local_time: true
  development: true
  initial_fields:
    service: yantai
    env: test

db:
  driver: postgres
  dsn: "host=localhost port=5432 user=test dbname=test sslmode=disable"
  max_open_conns: 50
  max_idle_conns: 20
  conn_max_lifetime: 600
  slow_threshold: 100
  log_level: 3

cache:
  type: redis
  addr: redis.example.com:6379
  password: secret123
  db: 1
  pool_size: 20

auth:
  secret: my-secret-key
  expiration: 3600
  issuer: myapp
`)

	configPath := filepath.Join(tmpDir, "config.yaml")
	require.NoError(t, os.WriteFile(configPath, yamlContent, 0644))

	cfg, err := Load()
	require.NoError(t, err)
	require.NotNil(t, cfg)

	// Server
	assert.Equal(t, 9090, cfg.Server.Port)
	assert.Equal(t, 15, cfg.Server.ReadTimeout)
	assert.Equal(t, 20, cfg.Server.WriteTimeout)
	// Other server fields should use defaults
	assert.Equal(t, 10, cfg.Server.ShutdownTimeout)
	assert.Equal(t, 1048576, cfg.Server.MaxHeaderBytes)

	// Log
	assert.Equal(t, "debug", cfg.Log.Level)
	assert.Equal(t, "console", cfg.Log.Format)
	assert.Equal(t, []string{"stdout", "file"}, cfg.Log.Outputs)
	assert.True(t, cfg.Log.Development)
	assert.Equal(t, "/var/log/app.log", cfg.Log.File.Path)
	assert.Equal(t, 200, cfg.Log.File.MaxSize)
	assert.Equal(t, 10, cfg.Log.File.MaxBackups)
	assert.Equal(t, 7, cfg.Log.File.MaxAge)
	assert.False(t, cfg.Log.File.Compress)
	assert.True(t, cfg.Log.File.LocalTime)
	assert.Equal(t, map[string]any{"service": "yantai", "env": "test"}, cfg.Log.InitialFields)

	// DB
	assert.Equal(t, "postgres", cfg.DB.Driver)
	assert.Equal(t, "host=localhost port=5432 user=test dbname=test sslmode=disable", cfg.DB.DSN)
	assert.Equal(t, 50, cfg.DB.MaxOpenConns)
	assert.Equal(t, 20, cfg.DB.MaxIdleConns)
	assert.Equal(t, 600, cfg.DB.ConnMaxLifetime)
	assert.Equal(t, 100, cfg.DB.SlowThreshold)
	assert.Equal(t, 3, cfg.DB.LogLevel)

	// Cache
	assert.Equal(t, "redis", cfg.Cache.Type)
	assert.Equal(t, "redis.example.com:6379", cfg.Cache.Addr)
	assert.Equal(t, "secret123", cfg.Cache.Password)
	assert.Equal(t, 1, cfg.Cache.DB)
	assert.Equal(t, 20, cfg.Cache.PoolSize)

	// Auth
	assert.Equal(t, "my-secret-key", cfg.Auth.Secret)
	assert.Equal(t, 3600, cfg.Auth.Expiration)
	assert.Equal(t, "myapp", cfg.Auth.Issuer)
}

func TestMustLoad(t *testing.T) {
	origDir, err := os.Getwd()
	require.NoError(t, err)
	tmpDir := t.TempDir()
	require.NoError(t, os.Chdir(tmpDir))
	defer func() { _ = os.Chdir(origDir) }()

	// MustLoad should not panic when no config file exists
	assert.NotPanics(t, func() {
		cfg := MustLoad()
		assert.NotNil(t, cfg)
		assert.Equal(t, 8080, cfg.Server.Port)
	})
}

func TestLoadWithEnvOverride(t *testing.T) {
	origDir, err := os.Getwd()
	require.NoError(t, err)
	tmpDir := t.TempDir()
	require.NoError(t, os.Chdir(tmpDir))
	defer func() { _ = os.Chdir(origDir) }()

	// Set env vars
	t.Setenv("APP_SERVER_PORT", "3000")
	t.Setenv("APP_LOG_LEVEL", "error")
	t.Setenv("APP_DB_DRIVER", "sqlite")
	t.Setenv("APP_CACHE_TYPE", "memory")
	t.Setenv("APP_AUTH_ISSUER", "test-issuer")

	cfg, err := Load()
	require.NoError(t, err)
	require.NotNil(t, cfg)

	assert.Equal(t, 3000, cfg.Server.Port)
	assert.Equal(t, "error", cfg.Log.Level)
	assert.Equal(t, "sqlite", cfg.DB.Driver)
	assert.Equal(t, "memory", cfg.Cache.Type)
	assert.Equal(t, "test-issuer", cfg.Auth.Issuer)

	// Other fields should remain at defaults
	assert.Equal(t, 30, cfg.Server.ReadTimeout)
	assert.Equal(t, "json", cfg.Log.Format)
}
