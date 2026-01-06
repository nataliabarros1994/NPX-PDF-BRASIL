package usage

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/pdfbrasil/api/internal/cache"
)

// Service provides usage tracking operations
type Service struct {
	db *pgxpool.Pool
}

// NewService creates a new usage service
func NewService(db *pgxpool.Pool) *Service {
	return &Service{db: db}
}

// UsageStats represents a user's usage statistics
type UsageStats struct {
	TodayOperations  int       `json:"today_operations"`
	MonthOperations  int       `json:"month_operations"`
	TotalOperations  int       `json:"total_operations"`
	StorageUsedBytes int64     `json:"storage_used_bytes"`
	LastOperationAt  *time.Time `json:"last_operation_at,omitempty"`
}

// UsageByTool represents usage breakdown by tool type
type UsageByTool struct {
	ToolType string `json:"tool_type"`
	Count    int    `json:"count"`
}

// UsageResponse is the full usage response
type UsageResponse struct {
	Stats     UsageStats    `json:"stats"`
	ByTool    []UsageByTool `json:"by_tool"`
	Limits    UsageLimits   `json:"limits"`
	IsPremium bool          `json:"is_premium"`
}

// UsageLimits represents the user's limits
type UsageLimits struct {
	DailyOperations   int   `json:"daily_operations"`
	MaxFileSize       int64 `json:"max_file_size_bytes"`
	FilesPerOperation int   `json:"files_per_operation"`
}

// GetUserUsage retrieves usage statistics for a user
func (s *Service) GetUserUsage(ctx context.Context, userID uuid.UUID, isPremium bool) (*UsageResponse, error) {
	stats, err := s.getUserStats(ctx, userID)
	if err != nil {
		return nil, err
	}

	byTool, err := s.getUsageByTool(ctx, userID)
	if err != nil {
		return nil, err
	}

	limits := getFreeLimits()
	if isPremium {
		limits = getPremiumLimits()
	}

	return &UsageResponse{
		Stats:     *stats,
		ByTool:    byTool,
		Limits:    limits,
		IsPremium: isPremium,
	}, nil
}

func (s *Service) getUserStats(ctx context.Context, userID uuid.UUID) (*UsageStats, error) {
	now := time.Now()
	startOfDay := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	startOfMonth := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())

	// Get today's operations
	var todayOps int
	err := s.db.QueryRow(ctx, `
		SELECT COUNT(*) FROM jobs
		WHERE user_id = $1 AND created_at >= $2
	`, userID, startOfDay).Scan(&todayOps)
	if err != nil {
		return nil, err
	}

	// Get this month's operations
	var monthOps int
	err = s.db.QueryRow(ctx, `
		SELECT COUNT(*) FROM jobs
		WHERE user_id = $1 AND created_at >= $2
	`, userID, startOfMonth).Scan(&monthOps)
	if err != nil {
		return nil, err
	}

	// Get total operations
	var totalOps int
	err = s.db.QueryRow(ctx, `
		SELECT COUNT(*) FROM jobs WHERE user_id = $1
	`, userID).Scan(&totalOps)
	if err != nil {
		return nil, err
	}

	// Get storage used
	var storageUsed int64
	err = s.db.QueryRow(ctx, `
		SELECT COALESCE(SUM(size_bytes), 0) FROM files WHERE user_id = $1
	`, userID).Scan(&storageUsed)
	if err != nil {
		return nil, err
	}

	// Get last operation time
	var lastOp *time.Time
	err = s.db.QueryRow(ctx, `
		SELECT MAX(created_at) FROM jobs WHERE user_id = $1
	`, userID).Scan(&lastOp)
	if err != nil {
		// Ignore error, just means no operations
	}

	return &UsageStats{
		TodayOperations:  todayOps,
		MonthOperations:  monthOps,
		TotalOperations:  totalOps,
		StorageUsedBytes: storageUsed,
		LastOperationAt:  lastOp,
	}, nil
}

func (s *Service) getUsageByTool(ctx context.Context, userID uuid.UUID) ([]UsageByTool, error) {
	rows, err := s.db.Query(ctx, `
		SELECT type, COUNT(*) as count
		FROM jobs
		WHERE user_id = $1
		GROUP BY type
		ORDER BY count DESC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []UsageByTool
	for rows.Next() {
		var u UsageByTool
		if err := rows.Scan(&u.ToolType, &u.Count); err != nil {
			return nil, err
		}
		result = append(result, u)
	}

	return result, nil
}

// CheckDailyLimit checks if user has exceeded daily operation limit
// Uses database count for display but Redis for atomic enforcement
func (s *Service) CheckDailyLimit(ctx context.Context, userID uuid.UUID, isPremium bool) (bool, int, error) {
	now := time.Now()
	startOfDay := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

	var todayOps int
	err := s.db.QueryRow(ctx, `
		SELECT COUNT(*) FROM jobs
		WHERE user_id = $1 AND created_at >= $2
	`, userID, startOfDay).Scan(&todayOps)
	if err != nil {
		return false, 0, err
	}

	limit := 5 // Free limit
	if isPremium {
		return true, todayOps, nil // Unlimited for premium
	}

	return todayOps < limit, todayOps, nil
}

// CheckAndIncrementDailyLimit atomically checks and increments daily operation count
// This prevents race conditions where multiple concurrent requests could bypass the limit
// Returns: (allowed bool, currentCount int, error)
func (s *Service) CheckAndIncrementDailyLimit(ctx context.Context, userID uuid.UUID, isPremium bool) (bool, int, error) {
	if isPremium {
		return true, 0, nil // Unlimited for premium
	}

	limit := int64(5) // Free limit

	// Use atomic Redis INCR to prevent race conditions
	count, err := cache.IncrementDailyOps(ctx, userID.String())
	if err != nil {
		// If Redis fails, fall back to database check (less secure but operational)
		return s.CheckDailyLimit(ctx, userID, isPremium)
	}

	// If count exceeds limit, decrement and reject
	if count > limit {
		// Decrement since we're rejecting this operation
		// This is a best-effort rollback
		if rollbackErr := cache.DecrementDailyOps(ctx, userID.String()); rollbackErr != nil {
			// Log but don't fail
		}
		return false, int(count - 1), nil
	}

	return true, int(count), nil
}

func getFreeLimits() UsageLimits {
	return UsageLimits{
		DailyOperations:   5,
		MaxFileSize:       15 * 1024 * 1024, // 15MB
		FilesPerOperation: 3,
	}
}

func getPremiumLimits() UsageLimits {
	return UsageLimits{
		DailyOperations:   -1, // Unlimited
		MaxFileSize:       100 * 1024 * 1024, // 100MB
		FilesPerOperation: 50,
	}
}
