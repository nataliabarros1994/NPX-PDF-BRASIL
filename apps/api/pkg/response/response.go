package response

import (
	"github.com/gofiber/fiber/v2"
)

// Response is the standard API response structure
type Response struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   *ErrorInfo  `json:"error,omitempty"`
}

// ErrorInfo contains error details
type ErrorInfo struct {
	Code    string      `json:"code"`
	Message string      `json:"message"`
	Details interface{} `json:"details,omitempty"`
}

// OK sends a successful response with data
func OK(c *fiber.Ctx, data interface{}) error {
	return c.JSON(Response{
		Success: true,
		Data:    data,
	})
}

// Created sends a 201 Created response with data
func Created(c *fiber.Ctx, data interface{}) error {
	return c.Status(fiber.StatusCreated).JSON(Response{
		Success: true,
		Data:    data,
	})
}

// NoContent sends a 204 No Content response
func NoContent(c *fiber.Ctx) error {
	return c.SendStatus(fiber.StatusNoContent)
}

// Error sends an error response
func Error(c *fiber.Ctx, status int, code, message string, details interface{}) error {
	return c.Status(status).JSON(Response{
		Success: false,
		Error: &ErrorInfo{
			Code:    code,
			Message: message,
			Details: details,
		},
	})
}

// BadRequest sends a 400 Bad Request error
func BadRequest(c *fiber.Ctx, message string) error {
	return Error(c, fiber.StatusBadRequest, "BAD_REQUEST", message, nil)
}

// ValidationError sends a 400 error with validation details
func ValidationError(c *fiber.Ctx, details interface{}) error {
	return Error(c, fiber.StatusBadRequest, "VALIDATION_ERROR", "Validation failed", details)
}

// Unauthorized sends a 401 Unauthorized error
func Unauthorized(c *fiber.Ctx, message string) error {
	if message == "" {
		message = "Unauthorized"
	}
	return Error(c, fiber.StatusUnauthorized, "UNAUTHORIZED", message, nil)
}

// Forbidden sends a 403 Forbidden error
func Forbidden(c *fiber.Ctx, message string) error {
	if message == "" {
		message = "Forbidden"
	}
	return Error(c, fiber.StatusForbidden, "FORBIDDEN", message, nil)
}

// NotFound sends a 404 Not Found error
func NotFound(c *fiber.Ctx, message string) error {
	if message == "" {
		message = "Resource not found"
	}
	return Error(c, fiber.StatusNotFound, "NOT_FOUND", message, nil)
}

// Conflict sends a 409 Conflict error
func Conflict(c *fiber.Ctx, message string) error {
	return Error(c, fiber.StatusConflict, "CONFLICT", message, nil)
}

// TooLarge sends a 413 Payload Too Large error
func TooLarge(c *fiber.Ctx, message string) error {
	if message == "" {
		message = "File too large"
	}
	return Error(c, fiber.StatusRequestEntityTooLarge, "PAYLOAD_TOO_LARGE", message, nil)
}

// UnsupportedType sends a 415 Unsupported Media Type error
func UnsupportedType(c *fiber.Ctx, message string) error {
	if message == "" {
		message = "Unsupported file type"
	}
	return Error(c, fiber.StatusUnsupportedMediaType, "UNSUPPORTED_MEDIA_TYPE", message, nil)
}

// RateLimited sends a 429 Too Many Requests error
func RateLimited(c *fiber.Ctx, message string) error {
	if message == "" {
		message = "Rate limit exceeded"
	}
	return Error(c, fiber.StatusTooManyRequests, "RATE_LIMITED", message, nil)
}

// InternalError sends a 500 Internal Server Error
func InternalError(c *fiber.Ctx, message string) error {
	if message == "" {
		message = "Internal server error"
	}
	return Error(c, fiber.StatusInternalServerError, "INTERNAL_ERROR", message, nil)
}

// ServiceUnavailable sends a 503 Service Unavailable error
func ServiceUnavailable(c *fiber.Ctx, message string) error {
	if message == "" {
		message = "Service temporarily unavailable"
	}
	return Error(c, fiber.StatusServiceUnavailable, "SERVICE_UNAVAILABLE", message, nil)
}

// InvalidPDF sends a 400 error for invalid PDF files
func InvalidPDF(c *fiber.Ctx, message string) error {
	if message == "" {
		message = "Invalid PDF file"
	}
	return Error(c, fiber.StatusBadRequest, "INVALID_PDF", message, nil)
}

// CorruptedPDF sends a 400 error for corrupted PDF files
func CorruptedPDF(c *fiber.Ctx, message string) error {
	if message == "" {
		message = "PDF file is corrupted"
	}
	return Error(c, fiber.StatusBadRequest, "CORRUPTED_PDF", message, nil)
}

// ProcessingTimeout sends a 500 error for processing timeout
func ProcessingTimeout(c *fiber.Ctx, message string) error {
	if message == "" {
		message = "Processing timed out"
	}
	return Error(c, fiber.StatusInternalServerError, "PROCESSING_TIMEOUT", message, nil)
}
