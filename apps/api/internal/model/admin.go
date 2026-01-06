package model

import (
	"time"

	"github.com/google/uuid"
)

// UserRole represents the role of a user in the system
type UserRole string

const (
	RoleUser  UserRole = "user"
	RoleAdmin UserRole = "admin"
)

// AdminUser represents an extended user view for admin purposes
type AdminUser struct {
	ID              uuid.UUID  `json:"id"`
	Email           string     `json:"email"`
	Name            *string    `json:"name,omitempty"`
	Role            UserRole   `json:"role"`
	Plan            string     `json:"plan"` // "free" or "premium"
	Status          string     `json:"status"` // "active" or "inactive"
	IsPremium       bool       `json:"is_premium"`
	PremiumUntil    *time.Time `json:"premium_until,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
	LastActivity    *time.Time `json:"last_activity,omitempty"`
	TotalOperations int        `json:"total_operations"`
	TotalRevenue    float64    `json:"total_revenue"`
}

// ToResponse converts AdminUser to a response format
func (u *AdminUser) ToResponse() map[string]interface{} {
	plan := "free"
	if u.IsPremium {
		plan = "premium"
	}
	status := "active"
	if u.Status != "" {
		status = u.Status
	}

	return map[string]interface{}{
		"id":               u.ID,
		"email":            u.Email,
		"name":             u.Name,
		"role":             u.Role,
		"plan":             plan,
		"status":           status,
		"created_at":       u.CreatedAt,
		"last_activity":    u.LastActivity,
		"total_operations": u.TotalOperations,
		"total_revenue":    u.TotalRevenue,
	}
}

// AdminMetricsOverview represents the main dashboard metrics
type AdminMetricsOverview struct {
	MRR                  float64 `json:"mrr"`
	MRRChange            float64 `json:"mrr_change"`
	ActiveUsers          int     `json:"active_users"`
	ActiveUsersChange    float64 `json:"active_users_change"`
	PremiumUsers         int     `json:"premium_users"`
	PremiumUsersChange   float64 `json:"premium_users_change"`
	ConversionRate       float64 `json:"conversion_rate"`
	ConversionRateChange float64 `json:"conversion_rate_change"`
	DailySignups         int     `json:"daily_signups"`
	DailyRevenue         float64 `json:"daily_revenue"`
	RevenueHistory       []RevenuePoint `json:"revenue_history"`
	SignupsHistory       []SignupsPoint `json:"signups_history"`
}

type RevenuePoint struct {
	Date    string  `json:"date"`
	Revenue float64 `json:"revenue"`
}

type SignupsPoint struct {
	Date    string `json:"date"`
	Signups int    `json:"signups"`
}

// AdminPayment represents a payment record for admin view
type AdminPayment struct {
	ID          uuid.UUID  `json:"id"`
	UserID      uuid.UUID  `json:"user_id"`
	UserName    *string    `json:"user_name"`
	UserEmail   string     `json:"user_email"`
	Amount      float64    `json:"amount"`
	Status      string     `json:"status"` // confirmed, pending, failed, refunded
	Method      string     `json:"method"` // pix, credit_card, boleto
	AsaasID     string     `json:"asaas_id"`
	CreatedAt   time.Time  `json:"created_at"`
	PaidAt      *time.Time `json:"paid_at"`
	Description string     `json:"description"`
}

// AdminSubscription represents a subscription for admin view
type AdminSubscription struct {
	ID                  uuid.UUID  `json:"id"`
	UserID              uuid.UUID  `json:"user_id"`
	UserName            *string    `json:"user_name"`
	UserEmail           string     `json:"user_email"`
	Plan                string     `json:"plan"`
	BillingCycle        string     `json:"billing_cycle"` // monthly, yearly
	Status              string     `json:"status"`        // active, canceled, past_due, trialing
	Amount              float64    `json:"amount"`
	StartedAt           time.Time  `json:"started_at"`
	CurrentPeriodEnd    time.Time  `json:"current_period_end"`
	CanceledAt          *time.Time `json:"canceled_at"`
	AsaasSubscriptionID string     `json:"asaas_subscription_id"`
}

// AdminRevenueData represents detailed revenue analytics
type AdminRevenueData struct {
	MRR               float64               `json:"mrr"`
	MRRChange         float64               `json:"mrr_change"`
	ARR               float64               `json:"arr"`
	TotalRevenue      float64               `json:"total_revenue"`
	AvgRevenuePerUser float64               `json:"avg_revenue_per_user"`
	ChurnRate         float64               `json:"churn_rate"`
	ChurnRateChange   float64               `json:"churn_rate_change"`
	LTV               float64               `json:"ltv"`
	MonthlyRevenue    []MonthlyRevenuePoint `json:"monthly_revenue"`
	RevenueByPlan     []RevenuePlanPoint    `json:"revenue_by_plan"`
	RevenueByMethod   []RevenueMethodPoint  `json:"revenue_by_method"`
	TopCustomers      []TopCustomer         `json:"top_customers"`
}

type MonthlyRevenuePoint struct {
	Month      string  `json:"month"`
	Revenue    float64 `json:"revenue"`
	NewMRR     float64 `json:"new_mrr"`
	ChurnedMRR float64 `json:"churned_mrr"`
}

type RevenuePlanPoint struct {
	Plan    string  `json:"plan"`
	Revenue float64 `json:"revenue"`
	Users   int     `json:"users"`
}

type RevenueMethodPoint struct {
	Method  string  `json:"method"`
	Revenue float64 `json:"revenue"`
	Count   int     `json:"count"`
}

type TopCustomer struct {
	Name       string    `json:"name"`
	Email      string    `json:"email"`
	TotalSpent float64   `json:"total_spent"`
	Since      time.Time `json:"since"`
}

// AdminUsageData represents usage analytics
type AdminUsageData struct {
	TotalOperations     int                      `json:"total_operations"`
	OperationsChange    float64                  `json:"operations_change"`
	TotalFilesProcessed int                      `json:"total_files_processed"`
	TotalStorageUsed    float64                  `json:"total_storage_used"` // in GB
	AvgProcessingTime   float64                  `json:"avg_processing_time"` // in seconds
	DailyOperations     []DailyOperationsPoint   `json:"daily_operations"`
	ToolUsage           []ToolUsagePoint         `json:"tool_usage"`
	HourlyDistribution  []HourlyDistributionPoint `json:"hourly_distribution"`
	ProcessingStats     ProcessingStats          `json:"processing_stats"`
	TopUsers            []TopUserUsage           `json:"top_users"`
}

type DailyOperationsPoint struct {
	Date       string `json:"date"`
	Operations int    `json:"operations"`
	Premium    int    `json:"premium"`
	Free       int    `json:"free"`
}

type ToolUsagePoint struct {
	Tool       string  `json:"tool"`
	Count      int     `json:"count"`
	Percentage float64 `json:"percentage"`
}

type HourlyDistributionPoint struct {
	Hour       string `json:"hour"`
	Operations int    `json:"operations"`
}

type ProcessingStats struct {
	Success  float64 `json:"success"`
	Failed   float64 `json:"failed"`
	AvgTime  float64 `json:"avg_time"`
	PeakHour string  `json:"peak_hour"`
}

type TopUserUsage struct {
	Name       string `json:"name"`
	Email      string `json:"email"`
	Operations int    `json:"operations"`
	Plan       string `json:"plan"`
}

// AuditLog represents an audit log entry
type AuditLog struct {
	ID        uuid.UUID `json:"id"`
	Action    string    `json:"action"`
	Severity  string    `json:"severity"` // info, warning, critical
	UserID    uuid.UUID `json:"user_id"`
	UserName  *string   `json:"user_name"`
	UserEmail string    `json:"user_email"`
	IPAddress string    `json:"ip_address"`
	UserAgent string    `json:"user_agent"`
	Details   string    `json:"details"`
	CreatedAt time.Time `json:"created_at"`
}

// AuditLogCreate represents data for creating an audit log
type AuditLogCreate struct {
	Action    string    `json:"action"`
	Severity  string    `json:"severity"`
	UserID    uuid.UUID `json:"user_id"`
	IPAddress string    `json:"ip_address"`
	UserAgent string    `json:"user_agent"`
	Details   string    `json:"details"`
}

// PaginatedResult represents a paginated response
type PaginatedResult[T any] struct {
	Items      []T `json:"items"`
	Total      int `json:"total"`
	Page       int `json:"page"`
	PageSize   int `json:"page_size"`
	TotalPages int `json:"total_pages"`
}

// AdminListParams represents common query params for admin lists
type AdminListParams struct {
	Page     int    `query:"page"`
	PageSize int    `query:"page_size"`
	Search   string `query:"search"`
	Sort     string `query:"sort"`
	Order    string `query:"order"` // asc or desc
}

// GetOffset returns the database offset for pagination
func (p *AdminListParams) GetOffset() int {
	if p.Page < 1 {
		p.Page = 1
	}
	if p.PageSize < 1 {
		p.PageSize = 10
	}
	if p.PageSize > 100 {
		p.PageSize = 100
	}
	return (p.Page - 1) * p.PageSize
}
