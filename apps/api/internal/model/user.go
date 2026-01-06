package model

import (
	"time"

	"github.com/google/uuid"
)

// User represents a user in the system
type User struct {
	ID                  uuid.UUID  `json:"id"`
	Email               string     `json:"email"`
	PasswordHash        string     `json:"-"` // Never expose password hash
	Name                *string    `json:"name,omitempty"`
	IsPremium           bool       `json:"is_premium"`
	PremiumUntil        *time.Time `json:"premium_until,omitempty"`
	AsaasCustomerID     *string    `json:"-"` // ASAAS customer ID
	AsaasSubscriptionID *string    `json:"-"` // ASAAS subscription ID
	CreatedAt           time.Time  `json:"created_at"`
	UpdatedAt           time.Time  `json:"updated_at"`
}

// UserCreate represents data for creating a new user
type UserCreate struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=8"`
	Name     string `json:"name,omitempty"`
}

// UserUpdate represents data for updating a user
type UserUpdate struct {
	Name *string `json:"name,omitempty"`
}

// UserResponse is the public representation of a user
type UserResponse struct {
	ID           uuid.UUID  `json:"id"`
	Email        string     `json:"email"`
	Name         *string    `json:"name,omitempty"`
	IsPremium    bool       `json:"is_premium"`
	PremiumUntil *time.Time `json:"premium_until,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
}

// ToResponse converts User to UserResponse
func (u *User) ToResponse() UserResponse {
	return UserResponse{
		ID:           u.ID,
		Email:        u.Email,
		Name:         u.Name,
		IsPremium:    u.IsPremium,
		PremiumUntil: u.PremiumUntil,
		CreatedAt:    u.CreatedAt,
	}
}

// UsageLimits returns the user's current limits
func (u *User) UsageLimits() UsageLimits {
	if u.IsPremium && u.PremiumUntil != nil && u.PremiumUntil.After(time.Now()) {
		return PremiumLimits
	}
	return FreeLimits
}

// UsageLimits defines operation limits for a user
type UsageLimits struct {
	FilesPerOperation int   `json:"files_per_operation"`
	FileSizeBytes     int64 `json:"file_size_bytes"`      // Max size per file
	TotalSizeBytes    int64 `json:"total_size_bytes"`     // Max total size per operation
	OperationsPerDay  int   `json:"operations_per_day"`
	FileRetentionMins int   `json:"file_retention_mins"`
	HasWatermark      bool  `json:"has_watermark"`
	QueuePriority     int   `json:"queue_priority"` // 1=low, 2=default, 3=critical
}

// FreeLimits are the limits for free users
var FreeLimits = UsageLimits{
	FilesPerOperation: 20,                // Spec: Max 20 files for Free
	FileSizeBytes:     15 * 1024 * 1024,  // 15MB per file
	TotalSizeBytes:    50 * 1024 * 1024,  // 50MB total per operation
	OperationsPerDay:  5,
	FileRetentionMins: 60, // 1 hour
	HasWatermark:      true,
	QueuePriority:     1,
}

// PremiumLimits are the limits for premium users
var PremiumLimits = UsageLimits{
	FilesPerOperation: 50,
	FileSizeBytes:     100 * 1024 * 1024, // 100MB per file
	TotalSizeBytes:    500 * 1024 * 1024, // 500MB total per operation
	OperationsPerDay:  -1,                // unlimited
	FileRetentionMins: 1440,              // 24 hours
	HasWatermark:      false,
	QueuePriority:     3,
}
