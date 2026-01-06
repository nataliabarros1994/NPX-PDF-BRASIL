package middleware

import (
	"fmt"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/limiter"
)

// RateLimitMiddleware creates a rate limiting middleware
func RateLimitMiddleware() fiber.Handler {
	return limiter.New(limiter.Config{
		Max:        100,             // 100 requests
		Expiration: 1 * time.Minute, // per minute
		KeyGenerator: func(c *fiber.Ctx) string {
			// Use IP address as key, or user ID if authenticated
			if userID := c.Locals("userID"); userID != nil {
				return fmt.Sprintf("user:%v", userID)
			}
			// Security: Use sanitized IP to prevent spoofing bypass
			return "ip:" + GetClientIP(c)
		},
		LimitReached: func(c *fiber.Ctx) error {
			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
				"success": false,
				"error": fiber.Map{
					"code":    "RATE_LIMITED",
					"message": "Too many requests. Please try again later.",
				},
			})
		},
	})
}

// UploadRateLimitMiddleware creates a stricter rate limit for uploads
func UploadRateLimitMiddleware() fiber.Handler {
	return limiter.New(limiter.Config{
		Max:        20,              // 20 uploads
		Expiration: 1 * time.Minute, // per minute
		KeyGenerator: func(c *fiber.Ctx) string {
			if userID := c.Locals("userID"); userID != nil {
				return fmt.Sprintf("upload:user:%v", userID)
			}
			// Security: Use sanitized IP to prevent spoofing bypass
			return "upload:ip:" + GetClientIP(c)
		},
		LimitReached: func(c *fiber.Ctx) error {
			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
				"success": false,
				"error": fiber.Map{
					"code":    "UPLOAD_RATE_LIMITED",
					"message": "Too many uploads. Please wait before uploading more files.",
				},
			})
		},
	})
}
