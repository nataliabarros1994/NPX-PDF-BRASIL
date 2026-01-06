package middleware

import (
	"github.com/gofiber/fiber/v2"

	"github.com/pdfbrasil/api/internal/config"
)

// SecurityHeadersMiddleware adds comprehensive security headers
func SecurityHeadersMiddleware(cfg *config.Config) fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Prevent clickjacking
		c.Set("X-Frame-Options", "DENY")

		// Prevent MIME type sniffing
		c.Set("X-Content-Type-Options", "nosniff")

		// XSS Protection (legacy but still useful)
		c.Set("X-XSS-Protection", "1; mode=block")

		// Referrer policy
		c.Set("Referrer-Policy", "strict-origin-when-cross-origin")

		// Permissions policy (disable dangerous features)
		c.Set("Permissions-Policy", "geolocation=(), microphone=(), camera=(), payment=()")

		// DNS prefetch control
		c.Set("X-DNS-Prefetch-Control", "off")

		// Download options
		c.Set("X-Download-Options", "noopen")

		// Permitted cross-domain policies
		c.Set("X-Permitted-Cross-Domain-Policies", "none")

		// HSTS (only in production with HTTPS)
		if cfg.Environment == "production" {
			c.Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains; preload")
		}

		// Content Security Policy
		csp := "default-src 'self'; " +
			"script-src 'self'; " +
			"style-src 'self' 'unsafe-inline'; " +
			"img-src 'self' data: blob:; " +
			"font-src 'self'; " +
			"connect-src 'self'; " +
			"frame-ancestors 'none'; " +
			"base-uri 'self'; " +
			"form-action 'self'"
		c.Set("Content-Security-Policy", csp)

		// Cross-Origin policies
		c.Set("Cross-Origin-Embedder-Policy", "require-corp")
		c.Set("Cross-Origin-Opener-Policy", "same-origin")
		c.Set("Cross-Origin-Resource-Policy", "same-origin")

		// Origin-Agent-Cluster
		c.Set("Origin-Agent-Cluster", "?1")

		return c.Next()
	}
}
