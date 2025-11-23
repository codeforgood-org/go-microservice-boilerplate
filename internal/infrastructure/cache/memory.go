package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"
)

type cacheItem struct {
	value      string
	expiration time.Time
}

// MemoryCache implements Cache interface with in-memory storage
type MemoryCache struct {
	items map[string]*cacheItem
	mu    sync.RWMutex
}

// NewMemoryCache creates a new in-memory cache
func NewMemoryCache() *MemoryCache {
	mc := &MemoryCache{
		items: make(map[string]*cacheItem),
	}

	// Start cleanup goroutine
	go mc.cleanupExpired()

	return mc
}

// Get retrieves a value from cache
func (m *MemoryCache) Get(ctx context.Context, key string) (string, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	item, exists := m.items[key]
	if !exists {
		return "", fmt.Errorf("key not found: %s", key)
	}

	if !item.expiration.IsZero() && time.Now().After(item.expiration) {
		return "", fmt.Errorf("key expired: %s", key)
	}

	return item.value, nil
}

// Set stores a value in cache
func (m *MemoryCache) Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	var val string
	switch v := value.(type) {
	case string:
		val = v
	default:
		data, err := json.Marshal(value)
		if err != nil {
			return fmt.Errorf("failed to marshal value: %w", err)
		}
		val = string(data)
	}

	var exp time.Time
	if expiration > 0 {
		exp = time.Now().Add(expiration)
	}

	m.items[key] = &cacheItem{
		value:      val,
		expiration: exp,
	}

	return nil
}

// Delete removes a key from cache
func (m *MemoryCache) Delete(ctx context.Context, key string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	delete(m.items, key)
	return nil
}

// Exists checks if a key exists
func (m *MemoryCache) Exists(ctx context.Context, key string) (bool, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	item, exists := m.items[key]
	if !exists {
		return false, nil
	}

	if !item.expiration.IsZero() && time.Now().After(item.expiration) {
		return false, nil
	}

	return true, nil
}

// Expire sets expiration time for a key
func (m *MemoryCache) Expire(ctx context.Context, key string, expiration time.Duration) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	item, exists := m.items[key]
	if !exists {
		return fmt.Errorf("key not found: %s", key)
	}

	if expiration > 0 {
		item.expiration = time.Now().Add(expiration)
	} else {
		item.expiration = time.Time{}
	}

	return nil
}

// Clear removes all keys from cache
func (m *MemoryCache) Clear(ctx context.Context) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.items = make(map[string]*cacheItem)
	return nil
}

// GetMultiple retrieves multiple values at once
func (m *MemoryCache) GetMultiple(ctx context.Context, keys []string) (map[string]string, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	result := make(map[string]string)
	now := time.Now()

	for _, key := range keys {
		item, exists := m.items[key]
		if !exists {
			continue
		}

		if !item.expiration.IsZero() && now.After(item.expiration) {
			continue
		}

		result[key] = item.value
	}

	return result, nil
}

// SetMultiple stores multiple values at once
func (m *MemoryCache) SetMultiple(ctx context.Context, items map[string]interface{}, expiration time.Duration) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	var exp time.Time
	if expiration > 0 {
		exp = time.Now().Add(expiration)
	}

	for key, value := range items {
		var val string
		switch v := value.(type) {
		case string:
			val = v
		default:
			data, err := json.Marshal(value)
			if err != nil {
				return fmt.Errorf("failed to marshal value for key %s: %w", key, err)
			}
			val = string(data)
		}

		m.items[key] = &cacheItem{
			value:      val,
			expiration: exp,
		}
	}

	return nil
}

// cleanupExpired removes expired items periodically
func (m *MemoryCache) cleanupExpired() {
	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		m.mu.Lock()
		now := time.Now()
		for key, item := range m.items {
			if !item.expiration.IsZero() && now.After(item.expiration) {
				delete(m.items, key)
			}
		}
		m.mu.Unlock()
	}
}

// Size returns the number of items in cache
func (m *MemoryCache) Size() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return len(m.items)
}
