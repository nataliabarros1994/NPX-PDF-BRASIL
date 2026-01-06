package cache

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/pdfbrasil/api/internal/config"
)

var (
	client *redis.Client
	once   sync.Once
)

// Connect establishes a connection to Redis
func Connect(cfg *config.Config) (*redis.Client, error) {
	var err error

	once.Do(func() {
		client = redis.NewClient(&redis.Options{
			Addr:         cfg.Redis.Host + ":" + cfg.Redis.Port,
			Password:     cfg.Redis.Password,
			DB:           cfg.Redis.DB,
			PoolSize:     20,
			MinIdleConns: 5,
			DialTimeout:  5 * time.Second,
			ReadTimeout:  3 * time.Second,
			WriteTimeout: 3 * time.Second,
		})

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		if _, pingErr := client.Ping(ctx).Result(); pingErr != nil {
			err = fmt.Errorf("failed to connect to Redis: %w", pingErr)
			return
		}
	})

	return client, err
}

// GetClient returns the Redis client
func GetClient() *redis.Client {
	return client
}

// Close closes the Redis connection
func Close() error {
	if client != nil {
		return client.Close()
	}
	return nil
}

// Health checks Redis connectivity
func Health(ctx context.Context) error {
	if client == nil {
		return fmt.Errorf("redis client not initialized")
	}
	_, err := client.Ping(ctx).Result()
	return err
}

// Set stores a value with expiration
func Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error {
	return client.Set(ctx, key, value, expiration).Err()
}

// Get retrieves a value
func Get(ctx context.Context, key string) (string, error) {
	return client.Get(ctx, key).Result()
}

// Delete removes a key
func Delete(ctx context.Context, keys ...string) error {
	return client.Del(ctx, keys...).Err()
}

// Exists checks if a key exists
func Exists(ctx context.Context, key string) (bool, error) {
	result, err := client.Exists(ctx, key).Result()
	return result > 0, err
}

// Token blacklist key prefixes
const (
	tokenBlacklistPrefix  = "token:blacklist:"
	refreshTokenPrefix    = "token:refresh:"
)

// BlacklistToken adds a token to the blacklist until it expires
// Used to invalidate tokens on logout
func BlacklistToken(ctx context.Context, tokenID string, expiration time.Duration) error {
	if client == nil {
		return fmt.Errorf("redis client not initialized")
	}
	key := tokenBlacklistPrefix + tokenID
	return client.Set(ctx, key, "1", expiration).Err()
}

// IsTokenBlacklisted checks if a token has been blacklisted
func IsTokenBlacklisted(ctx context.Context, tokenID string) (bool, error) {
	if client == nil {
		return false, fmt.Errorf("redis client not initialized")
	}
	key := tokenBlacklistPrefix + tokenID
	result, err := client.Exists(ctx, key).Result()
	if err != nil {
		return false, err
	}
	return result > 0, nil
}

// StoreRefreshToken stores a refresh token with its user ID for rotation tracking
func StoreRefreshToken(ctx context.Context, tokenID string, userID string, expiration time.Duration) error {
	if client == nil {
		return fmt.Errorf("redis client not initialized")
	}
	key := refreshTokenPrefix + tokenID
	return client.Set(ctx, key, userID, expiration).Err()
}

// InvalidateRefreshToken invalidates a refresh token (used during rotation)
func InvalidateRefreshToken(ctx context.Context, tokenID string) error {
	if client == nil {
		return fmt.Errorf("redis client not initialized")
	}
	key := refreshTokenPrefix + tokenID
	return client.Del(ctx, key).Err()
}

// IsRefreshTokenValid checks if a refresh token is still valid (not rotated)
func IsRefreshTokenValid(ctx context.Context, tokenID string) (bool, error) {
	if client == nil {
		return false, fmt.Errorf("redis client not initialized")
	}
	key := refreshTokenPrefix + tokenID
	result, err := client.Exists(ctx, key).Result()
	if err != nil {
		return false, err
	}
	return result > 0, nil
}

// IncrementDailyOps atomically increments daily operation count and returns new value
// Uses atomic INCR to prevent race conditions in quota checking
func IncrementDailyOps(ctx context.Context, userID string) (int64, error) {
	if client == nil {
		return 0, fmt.Errorf("redis client not initialized")
	}

	key := fmt.Sprintf("daily_ops:%s:%s", userID, time.Now().Format("2006-01-02"))

	// Use INCR for atomic increment
	count, err := client.Incr(ctx, key).Result()
	if err != nil {
		return 0, err
	}

	// Set expiry on first increment (key will expire at end of day + buffer)
	if count == 1 {
		// Expire at midnight + 1 hour buffer
		now := time.Now()
		endOfDay := time.Date(now.Year(), now.Month(), now.Day()+1, 1, 0, 0, 0, now.Location())
		ttl := time.Until(endOfDay)
		if err := client.Expire(ctx, key, ttl).Err(); err != nil {
			// Log but don't fail - the key will just persist longer
			fmt.Printf("Warning: failed to set expiry on daily ops key: %v\n", err)
		}
	}

	return count, nil
}

// GetDailyOps returns current daily operation count for a user
func GetDailyOps(ctx context.Context, userID string) (int64, error) {
	if client == nil {
		return 0, fmt.Errorf("redis client not initialized")
	}

	key := fmt.Sprintf("daily_ops:%s:%s", userID, time.Now().Format("2006-01-02"))
	count, err := client.Get(ctx, key).Int64()
	if err == redis.Nil {
		return 0, nil
	}
	return count, err
}

// DecrementDailyOps atomically decrements daily operation count (for rollback)
func DecrementDailyOps(ctx context.Context, userID string) error {
	if client == nil {
		return fmt.Errorf("redis client not initialized")
	}

	key := fmt.Sprintf("daily_ops:%s:%s", userID, time.Now().Format("2006-01-02"))
	return client.Decr(ctx, key).Err()
}
