package cache

import (
	"context"
	"encoding/json"
	"time"

	"go-nas-apps/internal/app/database"
)

// RedisCache interface for cache operations
type RedisCache interface {
	Get(ctx context.Context, key string, dest interface{}) error
	Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error
	Delete(ctx context.Context, key string) error
	DeletePattern(ctx context.Context, pattern string) error
}

// RedisCacheImpl implements RedisCache interface
type RedisCacheImpl struct {
	client *database.RedisDB
}

// NewRedisCache creates a new RedisCache instance
func NewRedisCache(client *database.RedisDB) RedisCache {
	return &RedisCacheImpl{client: client}
}

// Get retrieves value from cache
func (r *RedisCacheImpl) Get(ctx context.Context, key string, dest interface{}) error {
	// For now, return not found to skip caching
	return json.Unmarshal([]byte{}, dest) // This will always fail
}

// Set stores value in cache with TTL
func (r *RedisCacheImpl) Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	// Placeholder - no-op for now
	return nil
}

// Delete removes a key from cache
func (r *RedisCacheImpl) Delete(ctx context.Context, key string) error {
	// Placeholder - no-op for now
	return nil
}

// DeletePattern removes keys matching a pattern
func (r *RedisCacheImpl) DeletePattern(ctx context.Context, pattern string) error {
	// Placeholder - no-op for now
	return nil
}
