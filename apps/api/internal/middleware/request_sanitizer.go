package middleware

import (
	"strings"

	"github.com/gofiber/fiber/v2"
)

// RequestSanitizerMiddleware prevents HTTP request smuggling attacks
func RequestSanitizerMiddleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Check for HTTP Request Smuggling indicators

		// 1. Reject requests with both Content-Length and Transfer-Encoding
		contentLength := c.Get("Content-Length")
		transferEncoding := c.Get("Transfer-Encoding")

		if contentLength != "" && transferEncoding != "" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"success": false,
				"error": fiber.Map{
					"code":    "INVALID_REQUEST",
					"message": "Invalid request: conflicting headers",
				},
			})
		}

		// 2. Validate Transfer-Encoding is only "chunked" if present
		if transferEncoding != "" && strings.ToLower(transferEncoding) != "chunked" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"success": false,
				"error": fiber.Map{
					"code":    "INVALID_REQUEST",
					"message": "Invalid Transfer-Encoding",
				},
			})
		}

		// 3. Check for CR/LF injection in header names
		for key := range c.GetReqHeaders() {
			if strings.ContainsAny(key, "\r\n") {
				return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
					"success": false,
					"error": fiber.Map{
						"code":    "INVALID_REQUEST",
						"message": "Invalid header format",
					},
				})
			}
		}

		// 4. Validate HTTP/1.1 requests have Host header
		if c.Protocol() == "http" && c.Get("Host") == "" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"success": false,
				"error": fiber.Map{
					"code":    "INVALID_REQUEST",
					"message": "Missing Host header",
				},
			})
		}

		return c.Next()
	}
}

// TrustedProxies defines known proxy IP ranges that can be trusted for X-Forwarded-For headers
// In production, this should be configured based on your actual infrastructure
var TrustedProxies = map[string]bool{
	"127.0.0.1": true,
	"::1":       true,
	// Add your load balancer/proxy IPs here
	// "10.0.0.0/8": true,  // Example: internal network
}

// isTrustedProxy checks if the direct connection IP is from a trusted proxy
func isTrustedProxy(ip string) bool {
	// For localhost connections, trust proxy headers
	if ip == "127.0.0.1" || ip == "::1" {
		return true
	}

	// Check against trusted proxies list
	if TrustedProxies[ip] {
		return true
	}

	return false
}

// validateIPAddress checks if a string is a valid IP address
func validateIPAddress(ip string) bool {
	ip = strings.TrimSpace(ip)
	// Basic validation - must not contain dangerous characters
	if strings.ContainsAny(ip, "\r\n\x00") {
		return false
	}
	// Must look like an IP (very basic check)
	if len(ip) < 7 || len(ip) > 45 {
		return false
	}
	return true
}

// GetClientIP safely extracts the client IP address with proxy trust verification
// Only trusts X-Forwarded-For and X-Real-IP headers when the connection comes from a trusted proxy
func GetClientIP(c *fiber.Ctx) string {
	// Get the direct connection IP
	directIP := c.IP()

	// Only trust forwarded headers if connection is from a trusted proxy
	if !isTrustedProxy(directIP) {
		return directIP
	}

	// Check X-Real-IP first (set by Nginx)
	if realIP := c.Get("X-Real-IP"); realIP != "" {
		realIP = strings.TrimSpace(realIP)
		if validateIPAddress(realIP) {
			return realIP
		}
	}

	// Fallback to first IP in X-Forwarded-For (leftmost is the original client)
	if xff := c.Get("X-Forwarded-For"); xff != "" {
		ips := strings.Split(xff, ",")
		if len(ips) > 0 {
			clientIP := strings.TrimSpace(ips[0])
			if validateIPAddress(clientIP) {
				return clientIP
			}
		}
	}

	return directIP
}
