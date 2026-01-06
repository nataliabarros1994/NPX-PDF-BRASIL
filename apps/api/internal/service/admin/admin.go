package admin

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"github.com/pdfbrasil/api/internal/config"
	"github.com/pdfbrasil/api/internal/model"
	"github.com/pdfbrasil/api/internal/repository/postgres"
)

var (
	ErrUnauthorized   = errors.New("unauthorized access")
	ErrForbidden      = errors.New("admin access required")
	ErrUserNotFound   = errors.New("user not found")
	ErrInvalidRequest = errors.New("invalid request")
)

// Service provides admin operations
type Service struct {
	adminRepo *postgres.AdminRepository
	userRepo  *postgres.UserRepository
	cfg       *config.Config
}

// NewService creates a new admin service
func NewService(adminRepo *postgres.AdminRepository, userRepo *postgres.UserRepository, cfg *config.Config) *Service {
	return &Service{
		adminRepo: adminRepo,
		userRepo:  userRepo,
		cfg:       cfg,
	}
}

// ===========================================
// Authorization
// ===========================================

// IsAdmin checks if a user has admin privileges
func (s *Service) IsAdmin(ctx context.Context, userID uuid.UUID) (bool, error) {
	return s.adminRepo.IsAdmin(ctx, userID)
}

// ===========================================
// Users
// ===========================================

// ListUsersInput contains parameters for listing users
type ListUsersInput struct {
	Page     int    `query:"page"`
	PageSize int    `query:"page_size"`
	Search   string `query:"search"`
	Plan     string `query:"plan"`   // free, premium, or empty for all
	Status   string `query:"status"` // active, inactive, or empty for all
}

// ListUsersResult contains the paginated user list
type ListUsersResult struct {
	Items      []*model.AdminUser `json:"items"`
	Total      int                `json:"total"`
	Page       int                `json:"page"`
	PageSize   int                `json:"page_size"`
	TotalPages int                `json:"total_pages"`
}

// ListUsers retrieves a paginated list of users
func (s *Service) ListUsers(ctx context.Context, input ListUsersInput) (*ListUsersResult, error) {
	params := &model.AdminListParams{
		Page:     input.Page,
		PageSize: input.PageSize,
		Search:   input.Search,
	}

	if params.Page < 1 {
		params.Page = 1
	}
	if params.PageSize < 1 || params.PageSize > 100 {
		params.PageSize = 10
	}

	users, total, err := s.adminRepo.ListUsers(ctx, params, input.Plan, input.Status)
	if err != nil {
		return nil, fmt.Errorf("failed to list users: %w", err)
	}

	totalPages := (total + params.PageSize - 1) / params.PageSize

	return &ListUsersResult{
		Items:      users,
		Total:      total,
		Page:       params.Page,
		PageSize:   params.PageSize,
		TotalPages: totalPages,
	}, nil
}

// GetUser retrieves a single user by ID
func (s *Service) GetUser(ctx context.Context, userID uuid.UUID) (*model.AdminUser, error) {
	user, err := s.adminRepo.GetUserByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}
	if user == nil {
		return nil, ErrUserNotFound
	}
	return user, nil
}

// UpdateUserPlan updates a user's plan (free/premium)
func (s *Service) UpdateUserPlan(ctx context.Context, userID uuid.UUID, plan string) error {
	if plan != "free" && plan != "premium" {
		return ErrInvalidRequest
	}

	isPremium := plan == "premium"
	err := s.userRepo.UpdatePremiumStatus(ctx, userID, isPremium)
	if err != nil {
		return fmt.Errorf("failed to update user plan: %w", err)
	}

	return nil
}

// UpdateUserStatus updates a user's status (active/inactive)
func (s *Service) UpdateUserStatus(ctx context.Context, userID uuid.UUID, status string) error {
	if status != "active" && status != "inactive" {
		return ErrInvalidRequest
	}

	err := s.adminRepo.UpdateUserStatus(ctx, userID, status)
	if err != nil {
		return fmt.Errorf("failed to update user status: %w", err)
	}

	return nil
}

// ===========================================
// Metrics & Analytics
// ===========================================

// GetMetricsOverview retrieves the main dashboard metrics
func (s *Service) GetMetricsOverview(ctx context.Context) (*model.AdminMetricsOverview, error) {
	metrics, err := s.adminRepo.GetMetricsOverview(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get metrics overview: %w", err)
	}
	return metrics, nil
}

// GetRevenueData retrieves detailed revenue analytics
func (s *Service) GetRevenueData(ctx context.Context, period string) (*model.AdminRevenueData, error) {
	if period == "" {
		period = "6m"
	}
	data, err := s.adminRepo.GetRevenueData(ctx, period)
	if err != nil {
		return nil, fmt.Errorf("failed to get revenue data: %w", err)
	}
	return data, nil
}

// GetUsageData retrieves usage analytics
func (s *Service) GetUsageData(ctx context.Context, period string) (*model.AdminUsageData, error) {
	if period == "" {
		period = "7d"
	}
	data, err := s.adminRepo.GetUsageData(ctx, period)
	if err != nil {
		return nil, fmt.Errorf("failed to get usage data: %w", err)
	}
	return data, nil
}

// ===========================================
// Payments
// ===========================================

// ListPaymentsInput contains parameters for listing payments
type ListPaymentsInput struct {
	Page     int    `query:"page"`
	PageSize int    `query:"page_size"`
	Search   string `query:"search"`
	Status   string `query:"status"` // confirmed, pending, failed, refunded
	Method   string `query:"method"` // pix, credit_card, boleto
}

// ListPaymentsResult contains the paginated payment list
type ListPaymentsResult struct {
	Items      []*model.AdminPayment `json:"items"`
	Total      int                   `json:"total"`
	Page       int                   `json:"page"`
	PageSize   int                   `json:"page_size"`
	TotalPages int                   `json:"total_pages"`
}

// ListPayments retrieves a paginated list of payments
func (s *Service) ListPayments(ctx context.Context, input ListPaymentsInput) (*ListPaymentsResult, error) {
	params := &model.AdminListParams{
		Page:     input.Page,
		PageSize: input.PageSize,
		Search:   input.Search,
	}

	if params.Page < 1 {
		params.Page = 1
	}
	if params.PageSize < 1 || params.PageSize > 100 {
		params.PageSize = 10
	}

	payments, total, err := s.adminRepo.ListPayments(ctx, params, input.Status, input.Method)
	if err != nil {
		return nil, fmt.Errorf("failed to list payments: %w", err)
	}

	totalPages := (total + params.PageSize - 1) / params.PageSize

	return &ListPaymentsResult{
		Items:      payments,
		Total:      total,
		Page:       params.Page,
		PageSize:   params.PageSize,
		TotalPages: totalPages,
	}, nil
}

// RetryPayment attempts to retry a failed payment via ASAAS
// Note: This would need ASAAS API integration
func (s *Service) RetryPayment(ctx context.Context, paymentID uuid.UUID) error {
	// TODO: Implement ASAAS payment retry
	// For now, just return nil (mock success)
	return nil
}

// ===========================================
// Subscriptions
// ===========================================

// ListSubscriptionsInput contains parameters for listing subscriptions
type ListSubscriptionsInput struct {
	Page         int    `query:"page"`
	PageSize     int    `query:"page_size"`
	Search       string `query:"search"`
	Status       string `query:"status"`        // active, canceled, past_due, trialing
	BillingCycle string `query:"billing_cycle"` // monthly, yearly
}

// ListSubscriptionsResult contains the paginated subscription list
type ListSubscriptionsResult struct {
	Items      []*model.AdminSubscription `json:"items"`
	Total      int                        `json:"total"`
	Page       int                        `json:"page"`
	PageSize   int                        `json:"page_size"`
	TotalPages int                        `json:"total_pages"`
}

// ListSubscriptions retrieves a paginated list of subscriptions
func (s *Service) ListSubscriptions(ctx context.Context, input ListSubscriptionsInput) (*ListSubscriptionsResult, error) {
	params := &model.AdminListParams{
		Page:     input.Page,
		PageSize: input.PageSize,
		Search:   input.Search,
	}

	if params.Page < 1 {
		params.Page = 1
	}
	if params.PageSize < 1 || params.PageSize > 100 {
		params.PageSize = 10
	}

	subs, total, err := s.adminRepo.ListSubscriptions(ctx, params, input.Status, input.BillingCycle)
	if err != nil {
		return nil, fmt.Errorf("failed to list subscriptions: %w", err)
	}

	totalPages := (total + params.PageSize - 1) / params.PageSize

	return &ListSubscriptionsResult{
		Items:      subs,
		Total:      total,
		Page:       params.Page,
		PageSize:   params.PageSize,
		TotalPages: totalPages,
	}, nil
}

// ===========================================
// Audit Logs
// ===========================================

// ListAuditLogsInput contains parameters for listing audit logs
type ListAuditLogsInput struct {
	Page     int    `query:"page"`
	PageSize int    `query:"page_size"`
	Search   string `query:"search"`
	Action   string `query:"action"`   // login, logout, etc.
	Severity string `query:"severity"` // info, warning, critical
}

// ListAuditLogsResult contains the paginated audit log list
type ListAuditLogsResult struct {
	Items      []*model.AuditLog `json:"items"`
	Total      int               `json:"total"`
	Page       int               `json:"page"`
	PageSize   int               `json:"page_size"`
	TotalPages int               `json:"total_pages"`
}

// ListAuditLogs retrieves a paginated list of audit logs
func (s *Service) ListAuditLogs(ctx context.Context, input ListAuditLogsInput) (*ListAuditLogsResult, error) {
	params := &model.AdminListParams{
		Page:     input.Page,
		PageSize: input.PageSize,
		Search:   input.Search,
	}

	if params.Page < 1 {
		params.Page = 1
	}
	if params.PageSize < 1 || params.PageSize > 100 {
		params.PageSize = 15
	}

	logs, total, err := s.adminRepo.ListAuditLogs(ctx, params, input.Action, input.Severity)
	if err != nil {
		return nil, fmt.Errorf("failed to list audit logs: %w", err)
	}

	totalPages := (total + params.PageSize - 1) / params.PageSize

	return &ListAuditLogsResult{
		Items:      logs,
		Total:      total,
		Page:       params.Page,
		PageSize:   params.PageSize,
		TotalPages: totalPages,
	}, nil
}

// LogAuditEvent creates a new audit log entry
func (s *Service) LogAuditEvent(ctx context.Context, action, severity string, userID uuid.UUID, ipAddress, userAgent, details string) error {
	log := &model.AuditLogCreate{
		Action:    action,
		Severity:  severity,
		UserID:    userID,
		IPAddress: ipAddress,
		UserAgent: userAgent,
		Details:   details,
	}

	err := s.adminRepo.CreateAuditLog(ctx, log)
	if err != nil {
		return fmt.Errorf("failed to create audit log: %w", err)
	}

	return nil
}

// UpdateUserLastActivity updates the last activity timestamp for a user
func (s *Service) UpdateUserLastActivity(ctx context.Context, userID uuid.UUID) error {
	return s.adminRepo.UpdateLastActivity(ctx, userID)
}
