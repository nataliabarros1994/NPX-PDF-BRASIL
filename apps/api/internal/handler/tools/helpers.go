package tools

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"github.com/pdfbrasil/api/internal/model"
)

// GetUserContext extracts user information from request context
type UserContext struct {
	UserID    *uuid.UUID
	IsPremium bool
	Limits    model.UsageLimits
}

// GetUserContext extracts user ID and premium status from fiber context
func GetUserContext(c *fiber.Ctx) UserContext {
	ctx := UserContext{
		IsPremium: false,
		Limits:    model.FreeLimits,
	}

	// Get user ID if authenticated
	if id, ok := c.Locals("userID").(uuid.UUID); ok {
		ctx.UserID = &id
	}

	// Get premium status
	if isPremium, ok := c.Locals("isPremium").(bool); ok && isPremium {
		ctx.IsPremium = true
		ctx.Limits = model.PremiumLimits
	}

	return ctx
}

// IsPremiumRequired checks if the current tool requires premium access
// Phase 1 tools (MVP) are available to everyone with limits
// Phase 2-5 tools require premium for full access
func IsPremiumRequired(toolName string) bool {
	// Phase 1 MVP tools - available to everyone
	freeTools := map[string]bool{
		"merge":       true,
		"split":       true,
		"compress":    true,
		"rotate":      true,
		"pdf-to-jpg":  true,
		"jpg-to-pdf":  true,
		"pdf-to-image": true,
		"image-to-pdf": true,
	}

	return !freeTools[toolName]
}
