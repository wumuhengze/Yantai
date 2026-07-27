// Package cache provides a Cache interface with Redis and in-memory implementations.
// The in-memory implementation is for development/testing with zero external dependencies.
package cache

import (
	"context"
	"fmt"
	"time"
)

// Cache defines the interface for cache operations.
type Cache interface {
	// Get retrieves the value for the given key.
	// Returns the value as a string. If the key does not exist, returns an empty string
	// and no error.
	Get(ctx context.Context, key string) (string, error)

	// Set stores a value under the given key with a TTL.
	// The value is marshalled to string via fmt.Sprint before storage.
	// A zero or negative TTL means no expiration.
	Set(ctx context.Context, key string, value any, ttl time.Duration) error

	// Delete removes one or more keys.
	// Deleting a non-existent key is not an error.
	Delete(ctx context.Context, keys ...string) error

	// Exists returns the count of keys that exist.
	Exists(ctx context.Context, keys ...string) (int64, error)
}

// Config holds cache configuration with mapstructure tags for viper unmarshaling.
type Config struct {
	// Type selects the cache backend. Valid values: "redis", "memory".
	// Default: "memory"
	Type string `mapstructure:"type" json:"type" yaml:"type"`

	// Addr is the Redis server address. Only used when Type is "redis".
	// Default: "localhost:6379"
	Addr string `mapstructure:"addr" json:"addr" yaml:"addr"`

	// Password is the Redis AUTH password. Only used when Type is "redis".
	Password string `mapstructure:"password" json:"password" yaml:"password"`

	// DB is the Redis database index. Only used when Type is "redis".
	// Default: 0
	DB int `mapstructure:"db" json:"db" yaml:"db"`

	// PoolSize is the maximum number of socket connections to Redis.
	// Default: 10
	PoolSize int `mapstructure:"pool_size" json:"pool_size" yaml:"pool_size"`
}

// DefaultConfig returns a Config with sensible defaults (in-memory backend).
func DefaultConfig() *Config {
	return &Config{
		Type:     "memory",
		Addr:     "localhost:6379",
		Password: "",
		DB:       0,
		PoolSize: 10,
	}
}

// Init returns a Cache implementation based on cfg.Type.
//   - "redis"  → Redis implementation backed by go-redis/v9
//   - "memory" → in-memory implementation using sync.RWMutex
//
// Pass nil to use DefaultConfig().
func Init(cfg *Config) (Cache, error) {
	if cfg == nil {
		cfg = DefaultConfig()
	}

	switch cfg.Type {
	case "redis":
		return newRedisCache(cfg)
	case "memory":
		return NewMemoryCache(), nil
	default:
		return nil, fmt.Errorf("cache.Init: unknown type %q (want \"redis\" or \"memory\")", cfg.Type)
	}
}

// NewMemoryCache returns a standalone in-memory Cache.
// Useful for testing and development.
func NewMemoryCache() Cache {
	return &memoryCache{
		data: make(map[string]*entry),
	}
}
