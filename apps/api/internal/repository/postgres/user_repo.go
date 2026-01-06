package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/pdfbrasil/api/internal/model"
)

// UserRepository handles user database operations
type UserRepository struct {
	db *pgxpool.Pool
}

// NewUserRepository creates a new user repository
func NewUserRepository(db *pgxpool.Pool) *UserRepository {
	return &UserRepository{db: db}
}

// Create creates a new user
func (r *UserRepository) Create(ctx context.Context, email, passwordHash string, name *string) (*model.User, error) {
	query := `
		INSERT INTO users (email, password_hash, name)
		VALUES ($1, $2, $3)
		RETURNING id, email, password_hash, name, is_premium, premium_until, asaas_customer_id, asaas_subscription_id, created_at, updated_at
	`

	var u model.User
	err := r.db.QueryRow(ctx, query, email, passwordHash, name).Scan(
		&u.ID, &u.Email, &u.PasswordHash, &u.Name,
		&u.IsPremium, &u.PremiumUntil, &u.AsaasCustomerID, &u.AsaasSubscriptionID,
		&u.CreatedAt, &u.UpdatedAt,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	return &u, nil
}

// GetByID retrieves a user by ID
func (r *UserRepository) GetByID(ctx context.Context, id uuid.UUID) (*model.User, error) {
	query := `
		SELECT id, email, password_hash, name, is_premium, premium_until,
		       asaas_customer_id, asaas_subscription_id, created_at, updated_at
		FROM users
		WHERE id = $1
	`

	var u model.User
	err := r.db.QueryRow(ctx, query, id).Scan(
		&u.ID, &u.Email, &u.PasswordHash, &u.Name,
		&u.IsPremium, &u.PremiumUntil, &u.AsaasCustomerID, &u.AsaasSubscriptionID,
		&u.CreatedAt, &u.UpdatedAt,
	)

	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	return &u, nil
}

// GetByEmail retrieves a user by email
func (r *UserRepository) GetByEmail(ctx context.Context, email string) (*model.User, error) {
	query := `
		SELECT id, email, password_hash, name, is_premium, premium_until,
		       asaas_customer_id, asaas_subscription_id, created_at, updated_at
		FROM users
		WHERE email = $1
	`

	var u model.User
	err := r.db.QueryRow(ctx, query, email).Scan(
		&u.ID, &u.Email, &u.PasswordHash, &u.Name,
		&u.IsPremium, &u.PremiumUntil, &u.AsaasCustomerID, &u.AsaasSubscriptionID,
		&u.CreatedAt, &u.UpdatedAt,
	)

	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get user by email: %w", err)
	}

	return &u, nil
}

// EmailExists checks if an email is already registered
func (r *UserRepository) EmailExists(ctx context.Context, email string) (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM users WHERE email = $1)`
	var exists bool
	err := r.db.QueryRow(ctx, query, email).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("failed to check email existence: %w", err)
	}
	return exists, nil
}

// UpdateName updates a user's name
func (r *UserRepository) UpdateName(ctx context.Context, id uuid.UUID, name string) error {
	query := `UPDATE users SET name = $2, updated_at = NOW() WHERE id = $1`
	_, err := r.db.Exec(ctx, query, id, name)
	if err != nil {
		return fmt.Errorf("failed to update user name: %w", err)
	}
	return nil
}

// UpdatePassword updates a user's password
func (r *UserRepository) UpdatePassword(ctx context.Context, id uuid.UUID, passwordHash string) error {
	query := `UPDATE users SET password_hash = $2, updated_at = NOW() WHERE id = $1`
	_, err := r.db.Exec(ctx, query, id, passwordHash)
	if err != nil {
		return fmt.Errorf("failed to update user password: %w", err)
	}
	return nil
}

// SetPremium sets a user's premium status
func (r *UserRepository) SetPremium(ctx context.Context, id uuid.UUID, until time.Time) error {
	query := `
		UPDATE users
		SET is_premium = true, premium_until = $2, updated_at = NOW()
		WHERE id = $1
	`
	_, err := r.db.Exec(ctx, query, id, until)
	if err != nil {
		return fmt.Errorf("failed to set premium status: %w", err)
	}
	return nil
}

// RemovePremium removes a user's premium status
func (r *UserRepository) RemovePremium(ctx context.Context, id uuid.UUID) error {
	query := `
		UPDATE users
		SET is_premium = false, premium_until = NULL, updated_at = NOW()
		WHERE id = $1
	`
	_, err := r.db.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to remove premium status: %w", err)
	}
	return nil
}

// Delete deletes a user
func (r *UserRepository) Delete(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM users WHERE id = $1`
	_, err := r.db.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete user: %w", err)
	}
	return nil
}

// GetExpiredPremiumUsers returns users whose premium has expired
func (r *UserRepository) GetExpiredPremiumUsers(ctx context.Context) ([]*model.User, error) {
	query := `
		SELECT id, email, password_hash, name, is_premium, premium_until, created_at, updated_at
		FROM users
		WHERE is_premium = true AND premium_until < NOW()
	`

	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to query expired premium users: %w", err)
	}
	defer rows.Close()

	var users []*model.User
	for rows.Next() {
		var u model.User
		if err := rows.Scan(
			&u.ID, &u.Email, &u.PasswordHash, &u.Name,
			&u.IsPremium, &u.PremiumUntil, &u.CreatedAt, &u.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("failed to scan user: %w", err)
		}
		users = append(users, &u)
	}

	return users, nil
}

// Count returns the total number of users
func (r *UserRepository) Count(ctx context.Context) (int64, error) {
	var count int64
	err := r.db.QueryRow(ctx, `SELECT COUNT(*) FROM users`).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to count users: %w", err)
	}
	return count, nil
}

// CountPremium returns the number of premium users
func (r *UserRepository) CountPremium(ctx context.Context) (int64, error) {
	var count int64
	err := r.db.QueryRow(ctx, `SELECT COUNT(*) FROM users WHERE is_premium = true AND premium_until > NOW()`).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to count premium users: %w", err)
	}
	return count, nil
}

// UpdatePremiumStatus updates a user's premium status
func (r *UserRepository) UpdatePremiumStatus(ctx context.Context, id uuid.UUID, isPremium bool) error {
	var query string
	if isPremium {
		// Set premium with 1 month expiration (will be extended by subscription payments)
		query = `UPDATE users SET is_premium = true, premium_until = NOW() + INTERVAL '1 month', updated_at = NOW() WHERE id = $1`
	} else {
		query = `UPDATE users SET is_premium = false, premium_until = NULL, updated_at = NOW() WHERE id = $1`
	}
	_, err := r.db.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to update premium status: %w", err)
	}
	return nil
}

// UpdateAsaasCustomerID updates a user's ASAAS customer ID
func (r *UserRepository) UpdateAsaasCustomerID(ctx context.Context, id uuid.UUID, customerID string) error {
	query := `UPDATE users SET asaas_customer_id = $2, updated_at = NOW() WHERE id = $1`
	_, err := r.db.Exec(ctx, query, id, customerID)
	if err != nil {
		return fmt.Errorf("failed to update ASAAS customer ID: %w", err)
	}
	return nil
}

// UpdateAsaasSubscriptionID updates a user's ASAAS subscription ID
func (r *UserRepository) UpdateAsaasSubscriptionID(ctx context.Context, id uuid.UUID, subscriptionID string) error {
	query := `UPDATE users SET asaas_subscription_id = $2, updated_at = NOW() WHERE id = $1`
	_, err := r.db.Exec(ctx, query, id, subscriptionID)
	if err != nil {
		return fmt.Errorf("failed to update ASAAS subscription ID: %w", err)
	}
	return nil
}
