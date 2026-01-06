package handler

import (
	"errors"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"github.com/pdfbrasil/api/internal/config"
	"github.com/pdfbrasil/api/internal/service/admin"
	"github.com/pdfbrasil/api/pkg/response"
)

// AdminHandler handles admin operations
type AdminHandler struct {
	adminService *admin.Service
	cfg          *config.Config
}

// NewAdminHandler creates a new admin handler
func NewAdminHandler(adminService *admin.Service, cfg *config.Config) *AdminHandler {
	return &AdminHandler{
		adminService: adminService,
		cfg:          cfg,
	}
}

// ===========================================
// Metrics Overview
// ===========================================

// GetMetricsOverview handles GET /api/v1/admin/metrics/overview
func (h *AdminHandler) GetMetricsOverview(c *fiber.Ctx) error {
	metrics, err := h.adminService.GetMetricsOverview(c.Context())
	if err != nil {
		return response.InternalError(c, "Failed to fetch metrics")
	}

	return response.OK(c, metrics)
}

// ===========================================
// Users
// ===========================================

// GetUsers handles GET /api/v1/admin/users
func (h *AdminHandler) GetUsers(c *fiber.Ctx) error {
	input := admin.ListUsersInput{
		Page:     c.QueryInt("page", 1),
		PageSize: c.QueryInt("page_size", 10),
		Search:   c.Query("search"),
		Plan:     c.Query("plan"),
		Status:   c.Query("status"),
	}

	result, err := h.adminService.ListUsers(c.Context(), input)
	if err != nil {
		return response.InternalError(c, "Failed to fetch users")
	}

	return response.OK(c, result)
}

// GetUser handles GET /api/v1/admin/users/:id
func (h *AdminHandler) GetUser(c *fiber.Ctx) error {
	userID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.BadRequest(c, "Invalid user ID")
	}

	user, err := h.adminService.GetUser(c.Context(), userID)
	if err != nil {
		if errors.Is(err, admin.ErrUserNotFound) {
			return response.NotFound(c, "User not found")
		}
		return response.InternalError(c, "Failed to fetch user")
	}

	return response.OK(c, user)
}

// UpdateUserPlanRequest represents the request body for updating user plan
type UpdateUserPlanRequest struct {
	Plan string `json:"plan"` // "free" or "premium"
}

// UpdateUserPlan handles PATCH /api/v1/admin/users/:id/plan
func (h *AdminHandler) UpdateUserPlan(c *fiber.Ctx) error {
	userID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.BadRequest(c, "Invalid user ID")
	}

	var req UpdateUserPlanRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, "Invalid request body")
	}

	if req.Plan != "free" && req.Plan != "premium" {
		return response.BadRequest(c, "Plan must be 'free' or 'premium'")
	}

	err = h.adminService.UpdateUserPlan(c.Context(), userID, req.Plan)
	if err != nil {
		if errors.Is(err, admin.ErrInvalidRequest) {
			return response.BadRequest(c, "Invalid plan value")
		}
		return response.InternalError(c, "Failed to update user plan")
	}

	return response.OK(c, map[string]string{"message": "User plan updated successfully"})
}

// UpdateUserStatusRequest represents the request body for updating user status
type UpdateUserStatusRequest struct {
	Status string `json:"status"` // "active" or "inactive"
}

// UpdateUserStatus handles PATCH /api/v1/admin/users/:id/status
func (h *AdminHandler) UpdateUserStatus(c *fiber.Ctx) error {
	userID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.BadRequest(c, "Invalid user ID")
	}

	var req UpdateUserStatusRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, "Invalid request body")
	}

	if req.Status != "active" && req.Status != "inactive" {
		return response.BadRequest(c, "Status must be 'active' or 'inactive'")
	}

	err = h.adminService.UpdateUserStatus(c.Context(), userID, req.Status)
	if err != nil {
		if errors.Is(err, admin.ErrInvalidRequest) {
			return response.BadRequest(c, "Invalid status value")
		}
		return response.InternalError(c, "Failed to update user status")
	}

	return response.OK(c, map[string]string{"message": "User status updated successfully"})
}

// ===========================================
// Revenue
// ===========================================

// GetRevenue handles GET /api/v1/admin/revenue
func (h *AdminHandler) GetRevenue(c *fiber.Ctx) error {
	period := c.Query("period", "6m")

	data, err := h.adminService.GetRevenueData(c.Context(), period)
	if err != nil {
		return response.InternalError(c, "Failed to fetch revenue data")
	}

	return response.OK(c, data)
}

// ===========================================
// Payments
// ===========================================

// GetPayments handles GET /api/v1/admin/payments
func (h *AdminHandler) GetPayments(c *fiber.Ctx) error {
	input := admin.ListPaymentsInput{
		Page:     c.QueryInt("page", 1),
		PageSize: c.QueryInt("page_size", 10),
		Search:   c.Query("search"),
		Status:   c.Query("status"),
		Method:   c.Query("method"),
	}

	result, err := h.adminService.ListPayments(c.Context(), input)
	if err != nil {
		return response.InternalError(c, "Failed to fetch payments")
	}

	return response.OK(c, result)
}

// RetryPayment handles POST /api/v1/admin/payments/:id/retry
func (h *AdminHandler) RetryPayment(c *fiber.Ctx) error {
	paymentID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.BadRequest(c, "Invalid payment ID")
	}

	err = h.adminService.RetryPayment(c.Context(), paymentID)
	if err != nil {
		return response.InternalError(c, "Failed to retry payment")
	}

	return response.OK(c, map[string]string{"message": "Payment retry initiated"})
}

// ===========================================
// Subscriptions
// ===========================================

// GetSubscriptions handles GET /api/v1/admin/subscriptions
func (h *AdminHandler) GetSubscriptions(c *fiber.Ctx) error {
	input := admin.ListSubscriptionsInput{
		Page:         c.QueryInt("page", 1),
		PageSize:     c.QueryInt("page_size", 10),
		Search:       c.Query("search"),
		Status:       c.Query("status"),
		BillingCycle: c.Query("billing_cycle"),
	}

	result, err := h.adminService.ListSubscriptions(c.Context(), input)
	if err != nil {
		return response.InternalError(c, "Failed to fetch subscriptions")
	}

	return response.OK(c, result)
}

// ===========================================
// Usage
// ===========================================

// GetUsage handles GET /api/v1/admin/usage
func (h *AdminHandler) GetUsage(c *fiber.Ctx) error {
	period := c.Query("period", "7d")

	data, err := h.adminService.GetUsageData(c.Context(), period)
	if err != nil {
		return response.InternalError(c, "Failed to fetch usage data")
	}

	return response.OK(c, data)
}

// ===========================================
// Audit Logs
// ===========================================

// GetAuditLogs handles GET /api/v1/admin/audit
func (h *AdminHandler) GetAuditLogs(c *fiber.Ctx) error {
	input := admin.ListAuditLogsInput{
		Page:     c.QueryInt("page", 1),
		PageSize: c.QueryInt("page_size", 15),
		Search:   c.Query("search"),
		Action:   c.Query("action"),
		Severity: c.Query("severity"),
	}

	result, err := h.adminService.ListAuditLogs(c.Context(), input)
	if err != nil {
		return response.InternalError(c, "Failed to fetch audit logs")
	}

	return response.OK(c, result)
}
