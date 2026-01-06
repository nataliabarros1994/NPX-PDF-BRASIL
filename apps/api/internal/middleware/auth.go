package middleware

import (
	"context"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"

	"github.com/pdfbrasil/api/internal/cache"
	"github.com/pdfbrasil/api/internal/config"
	"github.com/pdfbrasil/api/pkg/response"
)

// JWTClaims represents the JWT claims structure
type JWTClaims struct {
	UserID    string `json:"user_id"`
	Email     string `json:"email"`
	IsPremium bool   `json:"is_premium"`
	jwt.RegisteredClaims
}

// AuthMiddleware creates a JWT authentication middleware
func AuthMiddleware(cfg *config.Config) fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Get Authorization header
		authHeader := c.Get("Authorization")
		if authHeader == "" {
			return response.Unauthorized(c, "Missing authorization header")
		}

		// Check Bearer prefix
		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			return response.Unauthorized(c, "Invalid authorization header format")
		}

		tokenString := parts[1]

		// Parse and validate token
		token, err := jwt.ParseWithClaims(tokenString, &JWTClaims{}, func(token *jwt.Token) (interface{}, error) {
			// Validate signing method
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fiber.NewError(fiber.StatusUnauthorized, "Invalid signing method")
			}
			return []byte(cfg.JWT.Secret), nil
		})

		if err != nil {
			return response.Unauthorized(c, "Invalid or expired token")
		}

		claims, ok := token.Claims.(*JWTClaims)
		if !ok || !token.Valid {
			return response.Unauthorized(c, "Invalid token claims")
		}

		// Validate issuer to prevent token confusion attacks
		if claims.Issuer != "pdf-brasil" {
			return response.Unauthorized(c, "Invalid token issuer")
		}

		// Security: Check if token has been blacklisted (logout)
		if claims.ID != "" {
			blacklisted, err := cache.IsTokenBlacklisted(c.Context(), claims.ID)
			if err == nil && blacklisted {
				return response.Unauthorized(c, "Token has been revoked")
			}
		}

		// Parse user ID
		userID, err := uuid.Parse(claims.UserID)
		if err != nil {
			return response.Unauthorized(c, "Invalid user ID in token")
		}

		// Store user info in context
		c.Locals("userID", userID)
		c.Locals("email", claims.Email)
		c.Locals("isPremium", claims.IsPremium)
		c.Locals("tokenID", claims.ID) // Store token ID for logout

		return c.Next()
	}
}

// OptionalAuthMiddleware extracts user info if token is present, but doesn't require it
func OptionalAuthMiddleware(cfg *config.Config) fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Get Authorization header
		authHeader := c.Get("Authorization")
		if authHeader == "" {
			// No token, continue without user context
			return c.Next()
		}

		// Check Bearer prefix
		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			// Invalid format, continue without user context
			return c.Next()
		}

		tokenString := parts[1]

		// Parse and validate token
		token, err := jwt.ParseWithClaims(tokenString, &JWTClaims{}, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fiber.NewError(fiber.StatusUnauthorized, "Invalid signing method")
			}
			return []byte(cfg.JWT.Secret), nil
		})

		if err != nil || !token.Valid {
			// Invalid token, continue without user context
			return c.Next()
		}

		claims, ok := token.Claims.(*JWTClaims)
		if !ok {
			return c.Next()
		}

		// Validate issuer to prevent token confusion attacks
		if claims.Issuer != "pdf-brasil" {
			return c.Next()
		}

		// Security: Check if token has been blacklisted (logout)
		if claims.ID != "" {
			blacklisted, _ := cache.IsTokenBlacklisted(c.Context(), claims.ID)
			if blacklisted {
				return c.Next() // Invalid token, continue without user context
			}
		}

		// Parse user ID
		userID, err := uuid.Parse(claims.UserID)
		if err != nil {
			return c.Next()
		}

		// Store user info in context
		c.Locals("userID", userID)
		c.Locals("email", claims.Email)
		c.Locals("isPremium", claims.IsPremium)
		c.Locals("tokenID", claims.ID)

		return c.Next()
	}
}

// GenerateAccessToken generates a new access token with unique JTI for blacklisting
func GenerateAccessToken(cfg *config.Config, userID uuid.UUID, email string, isPremium bool) (string, error) {
	tokenID := uuid.New().String() // Unique token ID for blacklisting

	claims := JWTClaims{
		UserID:    userID.String(),
		Email:     email,
		IsPremium: isPremium,
		RegisteredClaims: jwt.RegisteredClaims{
			ID:        tokenID, // JTI claim for token identification
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(cfg.JWT.AccessExpiry)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
			Issuer:    "pdf-brasil",
			Subject:   userID.String(),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(cfg.JWT.Secret))
}

// GenerateRefreshToken generates a new refresh token with unique JTI for rotation
func GenerateRefreshToken(cfg *config.Config, userID uuid.UUID) (string, error) {
	tokenID := uuid.New().String() // Unique token ID for rotation tracking

	claims := jwt.RegisteredClaims{
		ID:        tokenID, // JTI claim for token identification
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(cfg.JWT.RefreshExpiry)),
		IssuedAt:  jwt.NewNumericDate(time.Now()),
		NotBefore: jwt.NewNumericDate(time.Now()),
		Issuer:    "pdf-brasil",
		Subject:   userID.String(),
	}

	// Store refresh token in Redis for rotation tracking
	ctx := context.Background()
	if err := cache.StoreRefreshToken(
		ctx,
		tokenID,
		userID.String(),
		cfg.JWT.RefreshExpiry,
	); err != nil {
		// Log but don't fail - token will still work, just won't have rotation protection
		// In production, would use proper logging
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(cfg.JWT.Secret))
}

// ValidateRefreshToken validates a refresh token and returns the user ID
// Also checks if the token has been rotated (invalidated)
func ValidateRefreshToken(cfg *config.Config, tokenString string) (uuid.UUID, error) {
	token, err := jwt.ParseWithClaims(tokenString, &jwt.RegisteredClaims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fiber.NewError(fiber.StatusUnauthorized, "Invalid signing method")
		}
		return []byte(cfg.JWT.Secret), nil
	})

	if err != nil {
		return uuid.Nil, err
	}

	claims, ok := token.Claims.(*jwt.RegisteredClaims)
	if !ok || !token.Valid {
		return uuid.Nil, fiber.NewError(fiber.StatusUnauthorized, "Invalid token")
	}

	// Validate issuer to prevent token confusion attacks
	if claims.Issuer != "pdf-brasil" {
		return uuid.Nil, fiber.NewError(fiber.StatusUnauthorized, "Invalid token issuer")
	}

	// Security: Check if refresh token has been rotated (used and invalidated)
	if claims.ID != "" {
		ctx := context.Background()
		valid, err := cache.IsRefreshTokenValid(ctx, claims.ID)
		if err == nil && !valid {
			return uuid.Nil, fiber.NewError(fiber.StatusUnauthorized, "Refresh token has been revoked")
		}

		// Invalidate this refresh token (rotation) - it can only be used once
		if err := cache.InvalidateRefreshToken(ctx, claims.ID); err != nil {
			// Log but don't fail
		}
	}

	return uuid.Parse(claims.Subject)
}

// BlacklistAccessToken adds an access token to the blacklist
// Called during logout to prevent reuse of the token
func BlacklistAccessToken(ctx context.Context, tokenID string, expiry time.Duration) error {
	err := cache.BlacklistToken(ctx, tokenID, expiry)
	if err == nil {
		RecordTokenBlacklist()
	}
	return err
}
