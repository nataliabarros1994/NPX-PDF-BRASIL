package handler

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"github.com/pdfbrasil/api/internal/service/usage"
	"github.com/pdfbrasil/api/pkg/response"
)

// UserHandler handles user-related endpoints
type UserHandler struct {
	usageService *usage.Service
}

// NewUserHandler creates a new user handler
func NewUserHandler(usageService *usage.Service) *UserHandler {
	return &UserHandler{
		usageService: usageService,
	}
}

// GetUsage returns the user's usage statistics
func (h *UserHandler) GetUsage(c *fiber.Ctx) error {
	// Get user ID from context (set by auth middleware)
	userID, ok := c.Locals("userID").(uuid.UUID)
	if !ok {
		return response.Unauthorized(c, "Authentication required")
	}

	// Get premium status from context
	isPremium, _ := c.Locals("isPremium").(bool)

	// Get usage stats
	usageStats, err := h.usageService.GetUserUsage(c.Context(), userID, isPremium)
	if err != nil {
		return response.InternalError(c, "Failed to get usage statistics")
	}

	return response.OK(c, usageStats)
}
