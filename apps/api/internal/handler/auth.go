package handler

import (
	"errors"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"

	"github.com/pdfbrasil/api/internal/cache"
	"github.com/pdfbrasil/api/internal/config"
	"github.com/pdfbrasil/api/internal/middleware"
	"github.com/pdfbrasil/api/internal/security"
	"github.com/pdfbrasil/api/internal/service/auth"
	"github.com/pdfbrasil/api/internal/service/email"
	"github.com/pdfbrasil/api/pkg/response"
)

// AuthHandler handles authentication operations
type AuthHandler struct {
	authService    *auth.Service
	emailService   *email.Service
	cfg            *config.Config
	bruteForce     *security.BruteForceProtector
	auditLogger    *security.AuditLogger
	sanitizer      *security.Sanitizer
}

// NewAuthHandler creates a new auth handler
func NewAuthHandler(authService *auth.Service, emailService *email.Service, cfg *config.Config) *AuthHandler {
	// Get Redis client for brute force protection
	var redisClient *redis.Client
	if client := cache.GetClient(); client != nil {
		redisClient = client
	}

	return &AuthHandler{
		authService:    authService,
		emailService:   emailService,
		cfg:            cfg,
		bruteForce:     security.NewBruteForceProtector(redisClient),
		auditLogger:    security.NewAuditLogger(cfg.Environment),
		sanitizer:      security.NewSanitizer(),
	}
}

// RegisterRequest represents the registration request body
type RegisterRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Name     string `json:"name"`
}

// LoginRequest represents the login request body
type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// RefreshRequest represents the token refresh request body
type RefreshRequest struct {
	RefreshToken string `json:"refresh_token"`
}

// Register handles user registration
func (h *AuthHandler) Register(c *fiber.Ctx) error {
	var req RegisterRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, "Invalid request body")
	}

	// Sanitize and validate input
	email := h.sanitizer.SanitizeEmail(req.Email)
	name := h.sanitizer.SanitizeString(req.Name)

	if email == "" {
		return response.BadRequest(c, "Email is required")
	}
	if !h.sanitizer.ValidateEmail(email) {
		return response.BadRequest(c, "Invalid email format")
	}
	if req.Password == "" {
		return response.BadRequest(c, "Password is required")
	}

	// Validate password complexity
	if valid, msg := h.sanitizer.ValidatePassword(req.Password); !valid {
		return response.BadRequest(c, msg)
	}

	if name == "" {
		return response.BadRequest(c, "Name is required")
	}

	input := auth.RegisterInput{
		Email:    email,
		Password: req.Password,
		Name:     name,
	}

	ipAddress := middleware.GetClientIP(c)
	userAgent := c.Get("User-Agent")

	user, tokens, err := h.authService.Register(c.Context(), input)
	if err != nil {
		if errors.Is(err, auth.ErrEmailAlreadyExists) {
			return response.Conflict(c, "Email already registered")
		}
		return response.InternalError(c, "Failed to register user")
	}

	// Log successful registration
	h.auditLogger.Log(c.Context(), security.AuditEvent{
		EventType: security.AuditAccountCreated,
		UserID:    user.ID,
		Email:     email,
		IPAddress: ipAddress,
		UserAgent: userAgent,
		Success:   true,
	})

	// Send welcome email (async, don't block response)
	go func() {
		if err := h.emailService.SendWelcome(email, name); err != nil {
			// Log error but don't fail registration
			h.auditLogger.Log(c.Context(), security.AuditEvent{
				EventType: "email_send_failed",
				UserID:    user.ID,
				Email:     email,
				Success:   false,
				Details:   map[string]interface{}{"error": err.Error(), "type": "welcome"},
			})
		}
	}()

	// Set refresh token as httpOnly cookie
	h.setRefreshTokenCookie(c, tokens.RefreshToken)

	return response.Created(c, fiber.Map{
		"user":         user,
		"access_token": tokens.AccessToken,
		"expires_at":   tokens.ExpiresAt,
	})
}

// Login handles user authentication
func (h *AuthHandler) Login(c *fiber.Ctx) error {
	var req LoginRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, "Invalid request body")
	}

	// Sanitize email
	email := h.sanitizer.SanitizeEmail(req.Email)
	ipAddress := middleware.GetClientIP(c)
	userAgent := c.Get("User-Agent")

	if email == "" || req.Password == "" {
		return response.BadRequest(c, "Email and password are required")
	}

	// Create identifier for brute force protection (IP + email)
	identifier := ipAddress + ":" + strings.ToLower(email)

	// Check if locked due to too many failed attempts
	if locked, remaining := h.bruteForce.IsLocked(c.Context(), identifier); locked {
		h.auditLogger.LogAccountLocked(c.Context(), email, ipAddress, "Too many failed login attempts")
		return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
			"success": false,
			"error": fiber.Map{
				"code":    "ACCOUNT_LOCKED",
				"message": "Account temporarily locked due to too many failed attempts",
				"retry_after_seconds": int(remaining.Seconds()),
			},
		})
	}

	input := auth.LoginInput{
		Email:    email,
		Password: req.Password,
	}

	user, tokens, err := h.authService.Login(c.Context(), input)
	if err != nil {
		if errors.Is(err, auth.ErrInvalidCredentials) {
			// Record failed attempt
			locked, attemptsRemaining := h.bruteForce.RecordFailedAttempt(c.Context(), identifier)
			h.auditLogger.LogLogin(c.Context(), email, ipAddress, userAgent, false, "")

			if locked {
				h.auditLogger.LogAccountLocked(c.Context(), email, ipAddress, "Too many failed login attempts")
				return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
					"success": false,
					"error": fiber.Map{
						"code":    "ACCOUNT_LOCKED",
						"message": "Account temporarily locked due to too many failed attempts",
					},
				})
			}

			// Return remaining attempts in development for debugging
			if h.cfg.Environment != "production" {
				return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
					"success": false,
					"error": fiber.Map{
						"code":    "INVALID_CREDENTIALS",
						"message": "Invalid email or password",
						"attempts_remaining": attemptsRemaining,
					},
				})
			}

			return response.Unauthorized(c, "Invalid email or password")
		}
		return response.InternalError(c, "Failed to login")
	}

	// Clear failed attempts on successful login
	h.bruteForce.ClearAttempts(c.Context(), identifier)

	// Log successful login
	h.auditLogger.LogLogin(c.Context(), email, ipAddress, userAgent, true, user.ID)

	// Set refresh token as httpOnly cookie
	h.setRefreshTokenCookie(c, tokens.RefreshToken)

	return response.OK(c, fiber.Map{
		"user":         user,
		"access_token": tokens.AccessToken,
		"expires_at":   tokens.ExpiresAt,
	})
}

// Logout handles user logout
func (h *AuthHandler) Logout(c *fiber.Ctx) error {
	// Blacklist the current access token to prevent reuse
	if tokenID, ok := c.Locals("tokenID").(string); ok && tokenID != "" {
		// Blacklist for the remaining access token expiry duration
		if err := middleware.BlacklistAccessToken(c.Context(), tokenID, h.cfg.JWT.AccessExpiry); err != nil {
			// Log but don't fail logout
		}
	}

	// Also invalidate the refresh token if present
	refreshToken := c.Cookies("refresh_token")
	if refreshToken != "" {
		// Parse to get token ID and invalidate
		// This prevents the refresh token from being used after logout
		_, _ = middleware.ValidateRefreshToken(h.cfg, refreshToken) // This will invalidate it
	}

	// Clear refresh token cookie
	c.Cookie(&fiber.Cookie{
		Name:     "refresh_token",
		Value:    "",
		Expires:  time.Now().Add(-time.Hour),
		HTTPOnly: true,
		Secure:   h.cfg.Environment == "production",
		SameSite: "Lax",
		Path:     "/",
	})

	return response.OK(c, fiber.Map{
		"message": "Logged out successfully",
	})
}

// Refresh handles token refresh
func (h *AuthHandler) Refresh(c *fiber.Ctx) error {
	// Try to get refresh token from cookie first
	refreshToken := c.Cookies("refresh_token")

	// If not in cookie, try request body
	if refreshToken == "" {
		var req RefreshRequest
		if err := c.BodyParser(&req); err == nil {
			refreshToken = req.RefreshToken
		}
	}

	if refreshToken == "" {
		return response.Unauthorized(c, "Refresh token is required")
	}

	tokens, err := h.authService.RefreshTokens(c.Context(), refreshToken)
	if err != nil {
		if errors.Is(err, auth.ErrInvalidToken) {
			return response.Unauthorized(c, "Invalid or expired refresh token")
		}
		return response.InternalError(c, "Failed to refresh token")
	}

	// Set new refresh token as httpOnly cookie
	h.setRefreshTokenCookie(c, tokens.RefreshToken)

	return response.OK(c, fiber.Map{
		"access_token": tokens.AccessToken,
		"expires_at":   tokens.ExpiresAt,
	})
}

// GetMe returns the current authenticated user
func (h *AuthHandler) GetMe(c *fiber.Ctx) error {
	userID, ok := c.Locals("userID").(uuid.UUID)
	if !ok {
		return response.Unauthorized(c, "Authentication required")
	}

	user, err := h.authService.GetUser(c.Context(), userID)
	if err != nil {
		if errors.Is(err, auth.ErrUserNotFound) {
			return response.NotFound(c, "User not found")
		}
		return response.InternalError(c, "Failed to get user")
	}

	return response.OK(c, user)
}

// UpdatePasswordRequest represents the password update request
type UpdatePasswordRequest struct {
	CurrentPassword string `json:"current_password"`
	NewPassword     string `json:"new_password"`
}

// UpdatePassword handles password change
func (h *AuthHandler) UpdatePassword(c *fiber.Ctx) error {
	userID, ok := c.Locals("userID").(uuid.UUID)
	if !ok {
		return response.Unauthorized(c, "Authentication required")
	}

	var req UpdatePasswordRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, "Invalid request body")
	}

	if req.CurrentPassword == "" || req.NewPassword == "" {
		return response.BadRequest(c, "Current and new password are required")
	}

	// Validate new password complexity (same rules as registration)
	if valid, msg := h.sanitizer.ValidatePassword(req.NewPassword); !valid {
		return response.BadRequest(c, msg)
	}

	// Prevent password reuse
	if req.CurrentPassword == req.NewPassword {
		return response.BadRequest(c, "New password must be different from current password")
	}

	err := h.authService.UpdatePassword(c.Context(), userID, req.CurrentPassword, req.NewPassword)
	if err != nil {
		if errors.Is(err, auth.ErrInvalidCredentials) {
			return response.Unauthorized(c, "Current password is incorrect")
		}
		return response.InternalError(c, "Failed to update password")
	}

	return response.OK(c, fiber.Map{
		"message": "Password updated successfully",
	})
}

// setRefreshTokenCookie sets the refresh token as an httpOnly cookie
func (h *AuthHandler) setRefreshTokenCookie(c *fiber.Ctx, token string) {
	c.Cookie(&fiber.Cookie{
		Name:     "refresh_token",
		Value:    token,
		Expires:  time.Now().Add(h.cfg.JWT.RefreshExpiry),
		HTTPOnly: true,
		Secure:   h.cfg.Environment == "production",
		SameSite: "Lax",
		Path:     "/",
	})
}
