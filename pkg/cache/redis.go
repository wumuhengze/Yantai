package cache

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/wumuhengze/Yantai/pkg/log"
)

// redisCache implements Cache using a Redis backend.
type redisCache struct {
	client *redis.Client
}

// newRedisCache creates and returns a new Redis-backed Cache.
// It pings the Redis server and logs the connection status.
func newRedisCache(cfg *Config) (*redisCache, error) {
	client := redis.NewClient(&redis.Options{
		Addr:     cfg.Addr,
		Password: cfg.Password,
		DB:       cfg.DB,
		PoolSize: cfg.PoolSize,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("cache.redis: failed to connect to %s: %w", cfg.Addr, err)
	}

	addr := cfg.Addr
	if addr == "" {
		addr = "localhost:6379"
	}

	log.Infof("redis cache connected to %s (db=%d, pool_size=%d)",
		addr, cfg.DB, cfg.PoolSize)

	return &redisCache{client: client}, nil
}

// Get retrieves the string value for the given key.
// Returns redis.Nil error equivalent to a cache miss (empty string, nil error).
func (r *redisCache) Get(ctx context.Context, key string) (string, error) {
	val, err := r.client.Get(ctx, key).Result()
	if err == redis.Nil {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("cache.redis.Get(%q): %w", key, err)
	}
	return val, nil
}

// Set stores a value under the given key with a TTL.
// The value is converted to string via fmt.Sprint.
func (r *redisCache) Set(ctx context.Context, key string, value any, ttl time.Duration) error {
	str := fmt.Sprint(value)
	if err := r.client.Set(ctx, key, str, ttl).Err(); err != nil {
		return fmt.Errorf("cache.redis.Set(%q): %w", key, err)
	}
	return nil
}

// Delete removes one or more keys.
func (r *redisCache) Delete(ctx context.Context, keys ...string) error {
	if len(keys) == 0 {
		return nil
	}
	if err := r.client.Del(ctx, keys...).Err(); err != nil {
		return fmt.Errorf("cache.redis.Del(%v): %w", keys, err)
	}
	return nil
}

// Exists returns the count of keys that exist.
func (r *redisCache) Exists(ctx context.Context, keys ...string) (int64, error) {
	if len(keys) == 0 {
		return 0, nil
	}
	n, err := r.client.Exists(ctx, keys...).Result()
	if err != nil {
		return 0, fmt.Errorf("cache.redis.Exists(%v): %w", keys, err)
	}
	return n, nil
}
