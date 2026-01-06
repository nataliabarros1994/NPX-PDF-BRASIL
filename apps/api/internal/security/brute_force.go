package security

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	MaxLoginAttempts     = 5
	LockoutDuration      = 15 * time.Minute
	AttemptWindowMinutes = 15
)

// BruteForceProtector tracks failed login attempts and locks accounts
type BruteForceProtector struct {
	redisClient *redis.Client
	memoryStore map[string]*loginAttempt
	mu          sync.RWMutex
}

type loginAttempt struct {
	Count     int
	FirstAt   time.Time
	LockedAt  *time.Time
}

// NewBruteForceProtector creates a new brute force protector
func NewBruteForceProtector(redisClient *redis.Client) *BruteForceProtector {
	return &BruteForceProtector{
		redisClient: redisClient,
		memoryStore: make(map[string]*loginAttempt),
	}
}

// IsLocked checks if the identifier is currently locked out
func (b *BruteForceProtector) IsLocked(ctx context.Context, identifier string) (bool, time.Duration) {
	lockKey := fmt.Sprintf("lockout:%s", identifier)

	// Try Redis first
	if b.redisClient != nil {
		ttl, err := b.redisClient.TTL(ctx, lockKey).Result()
		if err == nil && ttl > 0 {
			return true, ttl
		}
	}

	// Fallback to memory
	b.mu.RLock()
	attempt, exists := b.memoryStore[identifier]
	b.mu.RUnlock()

	if !exists || attempt.LockedAt == nil {
		return false, 0
	}

	remaining := LockoutDuration - time.Since(*attempt.LockedAt)
	if remaining <= 0 {
		b.ClearAttempts(ctx, identifier)
		return false, 0
	}

	return true, remaining
}

// RecordFailedAttempt records a failed login attempt
func (b *BruteForceProtector) RecordFailedAttempt(ctx context.Context, identifier string) (locked bool, attemptsRemaining int) {
	attemptKey := fmt.Sprintf("attempts:%s", identifier)
	lockKey := fmt.Sprintf("lockout:%s", identifier)

	// Try Redis first
	if b.redisClient != nil {
		count, err := b.redisClient.Incr(ctx, attemptKey).Result()
		if err == nil {
			if count == 1 {
				b.redisClient.Expire(ctx, attemptKey, time.Duration(AttemptWindowMinutes)*time.Minute)
			}

			if count >= int64(MaxLoginAttempts) {
				b.redisClient.Set(ctx, lockKey, "locked", LockoutDuration)
				b.redisClient.Del(ctx, attemptKey)
				return true, 0
			}

			return false, MaxLoginAttempts - int(count)
		}
	}

	// Fallback to memory
	b.mu.Lock()
	defer b.mu.Unlock()

	attempt, exists := b.memoryStore[identifier]
	if !exists || time.Since(attempt.FirstAt) > time.Duration(AttemptWindowMinutes)*time.Minute {
		attempt = &loginAttempt{
			Count:   0,
			FirstAt: time.Now(),
		}
		b.memoryStore[identifier] = attempt
	}

	attempt.Count++

	if attempt.Count >= MaxLoginAttempts {
		now := time.Now()
		attempt.LockedAt = &now
		return true, 0
	}

	return false, MaxLoginAttempts - attempt.Count
}

// ClearAttempts clears login attempts after successful login
func (b *BruteForceProtector) ClearAttempts(ctx context.Context, identifier string) {
	attemptKey := fmt.Sprintf("attempts:%s", identifier)
	lockKey := fmt.Sprintf("lockout:%s", identifier)

	// Clear Redis
	if b.redisClient != nil {
		b.redisClient.Del(ctx, attemptKey, lockKey)
	}

	// Clear memory
	b.mu.Lock()
	delete(b.memoryStore, identifier)
	b.mu.Unlock()
}
