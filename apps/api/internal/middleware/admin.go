package middleware

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"github.com/pdfbrasil/api/internal/repository/postgres"
	"github.com/pdfbrasil/api/pkg/response"
)

// AdminMiddleware creates a middleware that checks if the user has admin privileges
// This middleware should be used AFTER AuthMiddleware
func AdminMiddleware(adminRepo *postgres.AdminRepository) fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Get user ID from context (set by AuthMiddleware)
		userID, ok := c.Locals("userID").(uuid.UUID)
		if !ok {
			return response.Unauthorized(c, "Authentication required")
		}

		// Check if user is admin
		isAdmin, err := adminRepo.IsAdmin(c.Context(), userID)
		if err != nil {
			return response.InternalError(c, "Failed to verify admin status")
		}

		if !isAdmin {
			return response.Forbidden(c, "Admin access required")
		}

		// Set admin flag in context
		c.Locals("isAdmin", true)

		return c.Next()
	}
}

// AdminOrOwnerMiddleware creates a middleware that allows access if:
// 1. The user is an admin, OR
// 2. The user is accessing their own resource (userID matches param)
// This is useful for endpoints like GET /users/:id that should allow self-access
func AdminOrOwnerMiddleware(adminRepo *postgres.AdminRepository, paramName string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Get user ID from context (set by AuthMiddleware)
		userID, ok := c.Locals("userID").(uuid.UUID)
		if !ok {
			return response.Unauthorized(c, "Authentication required")
		}

		// Check if accessing own resource
		resourceID, err := uuid.Parse(c.Params(paramName))
		if err == nil && resourceID == userID {
			// User is accessing their own resource
			return c.Next()
		}

		// Check if user is admin
		isAdmin, err := adminRepo.IsAdmin(c.Context(), userID)
		if err != nil {
			return response.InternalError(c, "Failed to verify admin status")
		}

		if !isAdmin {
			return response.Forbidden(c, "Admin access required")
		}

		// Set admin flag in context
		c.Locals("isAdmin", true)

		return c.Next()
	}
}
