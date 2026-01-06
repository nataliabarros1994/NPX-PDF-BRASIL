package middleware

import (
	"github.com/gofiber/fiber/v2"
)

const (
	DefaultBodyLimit  = 1 * 1024 * 1024   // 1 MB
	JSONBodyLimit     = 256 * 1024         // 256 KB
	WebhookBodyLimit  = 64 * 1024          // 64 KB
	UploadBodyLimit   = 100 * 1024 * 1024  // 100 MB
)

// BodyLimitMiddleware creates a body size limit middleware
func BodyLimitMiddleware(limit int) fiber.Handler {
	return func(c *fiber.Ctx) error {
		if c.Request().Header.ContentLength() > limit {
			return c.Status(fiber.StatusRequestEntityTooLarge).JSON(fiber.Map{
				"success": false,
				"error": fiber.Map{
					"code":    "PAYLOAD_TOO_LARGE",
					"message": "Request body too large",
				},
			})
		}
		return c.Next()
	}
}

// JSONBodyLimitMiddleware limits JSON request bodies to 256KB
func JSONBodyLimitMiddleware() fiber.Handler {
	return BodyLimitMiddleware(JSONBodyLimit)
}

// WebhookBodyLimitMiddleware limits webhook bodies to 64KB
func WebhookBodyLimitMiddleware() fiber.Handler {
	return BodyLimitMiddleware(WebhookBodyLimit)
}

// UploadBodyLimitMiddleware limits upload bodies to 100MB
func UploadBodyLimitMiddleware() fiber.Handler {
	return BodyLimitMiddleware(UploadBodyLimit)
}
