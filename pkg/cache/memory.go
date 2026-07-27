package cache

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// entry holds a cached value with an optional expiration time.
type entry struct {
	value  string
	expiry time.Time
}

// expired returns true if the entry has a non-zero expiry that has passed.
func (e *entry) expired() bool {
	return !e.expiry.IsZero() && time.Now().After(e.expiry)
}

// memoryCache implements Cache using an in-memory map protected by a RWMutex.
// Expired entries are lazily evicted on Get.
type memoryCache struct {
	mu   sync.RWMutex
	data map[string]*entry
}

// Get retrieves the value for the given key.
// Expired entries are treated as missing (empty string, nil error).
func (m *memoryCache) Get(_ context.Context, key string) (string, error) {
	m.mu.RLock()
	e, ok := m.data[key]
	m.mu.RUnlock()

	if !ok {
		return "", nil
	}

	// Lazy expiration check.
	if e.expired() {
		m.mu.Lock()
		// Double-check inside write lock to avoid race.
		if e2, ok2 := m.data[key]; ok2 && e2.expired() {
			delete(m.data, key)
		}
		m.mu.Unlock()
		return "", nil
	}

	return e.value, nil
}

// Set stores a value under the given key with a TTL.
// A zero or negative TTL means no expiration.
func (m *memoryCache) Set(_ context.Context, key string, value any, ttl time.Duration) error {
	str := fmt.Sprint(value)

	var expiry time.Time
	if ttl > 0 {
		expiry = time.Now().Add(ttl)
	}

	m.mu.Lock()
	m.data[key] = &entry{value: str, expiry: expiry}
	m.mu.Unlock()
	return nil
}

// Delete removes one or more keys.
// Deleting a non-existent key is not an error.
func (m *memoryCache) Delete(_ context.Context, keys ...string) error {
	m.mu.Lock()
	for _, key := range keys {
		delete(m.data, key)
	}
	m.mu.Unlock()
	return nil
}

// Exists returns the count of keys that exist (excluding expired entries).
func (m *memoryCache) Exists(_ context.Context, keys ...string) (int64, error) {
	if len(keys) == 0 {
		return 0, nil
	}

	var count int64
	m.mu.RLock()
	for _, key := range keys {
		if e, ok := m.data[key]; ok && !e.expired() {
			count++
		}
	}
	m.mu.RUnlock()
	return count, nil
}
