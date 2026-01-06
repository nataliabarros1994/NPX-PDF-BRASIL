package auth

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"github.com/pdfbrasil/api/internal/config"
	"github.com/pdfbrasil/api/internal/middleware"
	"github.com/pdfbrasil/api/internal/model"
	"github.com/pdfbrasil/api/internal/repository/postgres"
)

var (
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrEmailAlreadyExists = errors.New("email already registered")
	ErrUserNotFound       = errors.New("user not found")
	ErrInvalidToken       = errors.New("invalid or expired token")

	// dummyHash is a valid bcrypt hash used for timing attack prevention when user doesn't exist.
	// This ensures login attempts for non-existent users take similar time as real users.
	// Hash was generated with: bcrypt.GenerateFromPassword([]byte("timing-attack-prevention"), bcrypt.DefaultCost)
	dummyHash = "$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy"
)

// Service provides authentication operations
type Service struct {
	userRepo *postgres.UserRepository
	cfg      *config.Config
}

// NewService creates a new auth service
func NewService(userRepo *postgres.UserRepository, cfg *config.Config) *Service {
	return &Service{
		userRepo: userRepo,
		cfg:      cfg,
	}
}

// RegisterInput contains data for user registration
type RegisterInput struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=8"`
	Name     string `json:"name" validate:"required,min=2"`
}

// LoginInput contains data for user login
type LoginInput struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

// AuthTokens contains access and refresh tokens
type AuthTokens struct {
	AccessToken  string    `json:"access_token"`
	RefreshToken string    `json:"refresh_token"`
	ExpiresAt    time.Time `json:"expires_at"`
}

// UserResponse contains user data for API responses
type UserResponse struct {
	ID        string    `json:"id"`
	Email     string    `json:"email"`
	Name      string    `json:"name"`
	IsPremium bool      `json:"is_premium"`
	CreatedAt time.Time `json:"created_at"`
}

// Register creates a new user account
func (s *Service) Register(ctx context.Context, input RegisterInput) (*UserResponse, *AuthTokens, error) {
	// Check if email already exists
	existing, err := s.userRepo.GetByEmail(ctx, input.Email)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to check email: %w", err)
	}
	if existing != nil {
		return nil, nil, ErrEmailAlreadyExists
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to hash password: %w", err)
	}

	// Create user using repository method
	var name *string
	if input.Name != "" {
		name = &input.Name
	}

	user, err := s.userRepo.Create(ctx, input.Email, string(hashedPassword), name)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to create user: %w", err)
	}

	// Generate tokens
	tokens, err := s.generateTokens(user)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to generate tokens: %w", err)
	}

	userName := ""
	if user.Name != nil {
		userName = *user.Name
	}

	return &UserResponse{
		ID:        user.ID.String(),
		Email:     user.Email,
		Name:      userName,
		IsPremium: user.IsPremium,
		CreatedAt: user.CreatedAt,
	}, tokens, nil
}

// Login authenticates a user and returns tokens
func (s *Service) Login(ctx context.Context, input LoginInput) (*UserResponse, *AuthTokens, error) {
	// Find user by email
	user, err := s.userRepo.GetByEmail(ctx, input.Email)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to find user: %w", err)
	}

	// Timing attack prevention: always compare password hash
	// even if user doesn't exist, to prevent timing-based enumeration
	hashToCompare := dummyHash
	if user != nil {
		hashToCompare = user.PasswordHash
	}

	// Check password (always runs to prevent timing attacks)
	passwordErr := bcrypt.CompareHashAndPassword([]byte(hashToCompare), []byte(input.Password))

	// Return error if user not found OR password doesn't match
	if user == nil || passwordErr != nil {
		return nil, nil, ErrInvalidCredentials
	}

	// Generate tokens
	tokens, err := s.generateTokens(user)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to generate tokens: %w", err)
	}

	userName := ""
	if user.Name != nil {
		userName = *user.Name
	}

	return &UserResponse{
		ID:        user.ID.String(),
		Email:     user.Email,
		Name:      userName,
		IsPremium: user.IsPremium,
		CreatedAt: user.CreatedAt,
	}, tokens, nil
}

// RefreshTokens generates new tokens from a refresh token
func (s *Service) RefreshTokens(ctx context.Context, refreshToken string) (*AuthTokens, error) {
	// Validate refresh token
	userID, err := middleware.ValidateRefreshToken(s.cfg, refreshToken)
	if err != nil {
		return nil, ErrInvalidToken
	}

	// Get user
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to find user: %w", err)
	}
	if user == nil {
		return nil, ErrUserNotFound
	}

	// Generate new tokens
	return s.generateTokens(user)
}

// GetUser retrieves user by ID
func (s *Service) GetUser(ctx context.Context, userID uuid.UUID) (*UserResponse, error) {
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to find user: %w", err)
	}
	if user == nil {
		return nil, ErrUserNotFound
	}

	userName := ""
	if user.Name != nil {
		userName = *user.Name
	}

	return &UserResponse{
		ID:        user.ID.String(),
		Email:     user.Email,
		Name:      userName,
		IsPremium: user.IsPremium,
		CreatedAt: user.CreatedAt,
	}, nil
}

// UpdatePassword updates a user's password
func (s *Service) UpdatePassword(ctx context.Context, userID uuid.UUID, currentPassword, newPassword string) error {
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return fmt.Errorf("failed to find user: %w", err)
	}
	if user == nil {
		return ErrUserNotFound
	}

	// Verify current password
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(currentPassword)); err != nil {
		return ErrInvalidCredentials
	}

	// Hash new password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("failed to hash password: %w", err)
	}

	// Update password using repository method
	if err := s.userRepo.UpdatePassword(ctx, userID, string(hashedPassword)); err != nil {
		return fmt.Errorf("failed to update password: %w", err)
	}

	return nil
}

// generateTokens creates access and refresh tokens for a user
func (s *Service) generateTokens(user *model.User) (*AuthTokens, error) {
	accessToken, err := middleware.GenerateAccessToken(s.cfg, user.ID, user.Email, user.IsPremium)
	if err != nil {
		return nil, err
	}

	refreshToken, err := middleware.GenerateRefreshToken(s.cfg, user.ID)
	if err != nil {
		return nil, err
	}

	return &AuthTokens{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresAt:    time.Now().Add(s.cfg.JWT.AccessExpiry),
	}, nil
}
