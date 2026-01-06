package postgres

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/pdfbrasil/api/internal/model"
)

// AdminRepository handles admin-related database operations
type AdminRepository struct {
	db *pgxpool.Pool
}

// NewAdminRepository creates a new admin repository
func NewAdminRepository(db *pgxpool.Pool) *AdminRepository {
	return &AdminRepository{db: db}
}

// ===========================================
// User Role Management
// ===========================================

// IsAdmin checks if a user has admin role
func (r *AdminRepository) IsAdmin(ctx context.Context, userID uuid.UUID) (bool, error) {
	query := `SELECT role FROM users WHERE id = $1`
	var role string
	err := r.db.QueryRow(ctx, query, userID).Scan(&role)
	if err == pgx.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("failed to check admin status: %w", err)
	}
	return role == "admin", nil
}

// GetUserRole gets the role of a user
func (r *AdminRepository) GetUserRole(ctx context.Context, userID uuid.UUID) (string, error) {
	query := `SELECT COALESCE(role, 'user') FROM users WHERE id = $1`
	var role string
	err := r.db.QueryRow(ctx, query, userID).Scan(&role)
	if err == pgx.ErrNoRows {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("failed to get user role: %w", err)
	}
	return role, nil
}

// SetUserRole updates a user's role
func (r *AdminRepository) SetUserRole(ctx context.Context, userID uuid.UUID, role string) error {
	query := `UPDATE users SET role = $2, updated_at = NOW() WHERE id = $1`
	_, err := r.db.Exec(ctx, query, userID, role)
	if err != nil {
		return fmt.Errorf("failed to set user role: %w", err)
	}
	return nil
}

// ===========================================
// Admin Users List
// ===========================================

// ListUsers retrieves users with admin view fields
func (r *AdminRepository) ListUsers(ctx context.Context, params *model.AdminListParams, planFilter, statusFilter string) ([]*model.AdminUser, int, error) {
	// Build WHERE clauses
	conditions := []string{}
	args := []interface{}{}
	argIdx := 1

	if params.Search != "" {
		conditions = append(conditions, fmt.Sprintf("(u.email ILIKE $%d OR u.name ILIKE $%d)", argIdx, argIdx))
		args = append(args, "%"+params.Search+"%")
		argIdx++
	}

	if planFilter == "premium" {
		conditions = append(conditions, "u.is_premium = true")
	} else if planFilter == "free" {
		conditions = append(conditions, "u.is_premium = false")
	}

	if statusFilter == "active" {
		conditions = append(conditions, "COALESCE(u.status, 'active') = 'active'")
	} else if statusFilter == "inactive" {
		conditions = append(conditions, "u.status = 'inactive'")
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	// Count total
	countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM users u %s`, whereClause)
	var total int
	err := r.db.QueryRow(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count users: %w", err)
	}

	// Get data with pagination
	query := fmt.Sprintf(`
		SELECT
			u.id, u.email, u.name, COALESCE(u.role, 'user') as role,
			u.is_premium, u.premium_until, COALESCE(u.status, 'active') as status,
			u.created_at, u.last_activity,
			COALESCE(ops.total_operations, 0) as total_operations,
			COALESCE(rev.total_revenue, 0) as total_revenue
		FROM users u
		LEFT JOIN (
			SELECT user_id, COUNT(*) as total_operations
			FROM jobs
			GROUP BY user_id
		) ops ON u.id = ops.user_id
		LEFT JOIN (
			SELECT user_id, SUM(amount) as total_revenue
			FROM payments
			WHERE status = 'confirmed'
			GROUP BY user_id
		) rev ON u.id = rev.user_id
		%s
		ORDER BY u.created_at DESC
		LIMIT $%d OFFSET $%d
	`, whereClause, argIdx, argIdx+1)

	args = append(args, params.PageSize, params.GetOffset())

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to query users: %w", err)
	}
	defer rows.Close()

	var users []*model.AdminUser
	for rows.Next() {
		var u model.AdminUser
		if err := rows.Scan(
			&u.ID, &u.Email, &u.Name, &u.Role,
			&u.IsPremium, &u.PremiumUntil, &u.Status,
			&u.CreatedAt, &u.LastActivity,
			&u.TotalOperations, &u.TotalRevenue,
		); err != nil {
			return nil, 0, fmt.Errorf("failed to scan user: %w", err)
		}

		// Set plan based on is_premium
		if u.IsPremium {
			u.Plan = "premium"
		} else {
			u.Plan = "free"
		}

		users = append(users, &u)
	}

	if err = rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("rows iteration error: %w", err)
	}

	return users, total, nil
}

// GetUserByID retrieves a single user with admin view fields
func (r *AdminRepository) GetUserByID(ctx context.Context, userID uuid.UUID) (*model.AdminUser, error) {
	query := `
		SELECT
			u.id, u.email, u.name, COALESCE(u.role, 'user') as role,
			u.is_premium, u.premium_until, COALESCE(u.status, 'active') as status,
			u.created_at, u.last_activity,
			COALESCE(ops.total_operations, 0) as total_operations,
			COALESCE(rev.total_revenue, 0) as total_revenue
		FROM users u
		LEFT JOIN (
			SELECT user_id, COUNT(*) as total_operations
			FROM jobs
			WHERE user_id = $1
			GROUP BY user_id
		) ops ON u.id = ops.user_id
		LEFT JOIN (
			SELECT user_id, SUM(amount) as total_revenue
			FROM payments
			WHERE user_id = $1 AND status = 'confirmed'
			GROUP BY user_id
		) rev ON u.id = rev.user_id
		WHERE u.id = $1
	`

	var u model.AdminUser
	err := r.db.QueryRow(ctx, query, userID).Scan(
		&u.ID, &u.Email, &u.Name, &u.Role,
		&u.IsPremium, &u.PremiumUntil, &u.Status,
		&u.CreatedAt, &u.LastActivity,
		&u.TotalOperations, &u.TotalRevenue,
	)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	if u.IsPremium {
		u.Plan = "premium"
	} else {
		u.Plan = "free"
	}

	return &u, nil
}

// UpdateUserStatus updates a user's status
func (r *AdminRepository) UpdateUserStatus(ctx context.Context, userID uuid.UUID, status string) error {
	query := `UPDATE users SET status = $2, updated_at = NOW() WHERE id = $1`
	_, err := r.db.Exec(ctx, query, userID, status)
	if err != nil {
		return fmt.Errorf("failed to update user status: %w", err)
	}
	return nil
}

// UpdateLastActivity updates a user's last activity timestamp
func (r *AdminRepository) UpdateLastActivity(ctx context.Context, userID uuid.UUID) error {
	query := `UPDATE users SET last_activity = NOW() WHERE id = $1`
	_, err := r.db.Exec(ctx, query, userID)
	if err != nil {
		return fmt.Errorf("failed to update last activity: %w", err)
	}
	return nil
}

// ===========================================
// Metrics & Analytics
// ===========================================

// GetMetricsOverview retrieves dashboard metrics
func (r *AdminRepository) GetMetricsOverview(ctx context.Context) (*model.AdminMetricsOverview, error) {
	metrics := &model.AdminMetricsOverview{}

	// Get user counts
	var totalUsers, premiumUsers, activeUsers, prevTotalUsers, prevPremiumUsers, prevActiveUsers int
	now := time.Now()
	startOfMonth := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	startOfPrevMonth := startOfMonth.AddDate(0, -1, 0)
	startOfDay := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

	// Current month users
	r.db.QueryRow(ctx, `SELECT COUNT(*) FROM users WHERE created_at < $1`, startOfMonth.AddDate(0, 1, 0)).Scan(&totalUsers)
	r.db.QueryRow(ctx, `SELECT COUNT(*) FROM users WHERE is_premium = true AND premium_until > NOW()`).Scan(&premiumUsers)
	r.db.QueryRow(ctx, `SELECT COUNT(*) FROM users WHERE COALESCE(status, 'active') = 'active' AND (last_activity > NOW() - INTERVAL '30 days' OR created_at > NOW() - INTERVAL '30 days')`).Scan(&activeUsers)

	// Previous month users (for comparison)
	r.db.QueryRow(ctx, `SELECT COUNT(*) FROM users WHERE created_at < $1`, startOfMonth).Scan(&prevTotalUsers)
	r.db.QueryRow(ctx, `SELECT COUNT(*) FROM users WHERE is_premium = true AND created_at < $1`, startOfMonth).Scan(&prevPremiumUsers)
	r.db.QueryRow(ctx, `SELECT COUNT(*) FROM users WHERE COALESCE(status, 'active') = 'active' AND created_at < $1`, startOfMonth).Scan(&prevActiveUsers)

	metrics.ActiveUsers = activeUsers
	metrics.PremiumUsers = premiumUsers

	// Calculate changes
	if prevActiveUsers > 0 {
		metrics.ActiveUsersChange = float64(activeUsers-prevActiveUsers) / float64(prevActiveUsers) * 100
	}
	if prevPremiumUsers > 0 {
		metrics.PremiumUsersChange = float64(premiumUsers-prevPremiumUsers) / float64(prevPremiumUsers) * 100
	}

	// Conversion rate
	if totalUsers > 0 {
		metrics.ConversionRate = float64(premiumUsers) / float64(totalUsers) * 100
	}
	if prevTotalUsers > 0 && prevPremiumUsers > 0 {
		prevConversionRate := float64(prevPremiumUsers) / float64(prevTotalUsers) * 100
		metrics.ConversionRateChange = metrics.ConversionRate - prevConversionRate
	}

	// MRR calculation (sum of active subscriptions)
	var mrr, prevMrr float64
	r.db.QueryRow(ctx, `
		SELECT COALESCE(SUM(
			CASE
				WHEN billing_cycle = 'yearly' THEN amount / 12
				ELSE amount
			END
		), 0)
		FROM subscriptions
		WHERE status = 'active'
	`).Scan(&mrr)

	// Get previous MRR (approximation)
	r.db.QueryRow(ctx, `
		SELECT COALESCE(SUM(amount), 0)
		FROM payments
		WHERE status = 'confirmed'
		AND created_at >= $1 AND created_at < $2
	`, startOfPrevMonth, startOfMonth).Scan(&prevMrr)

	metrics.MRR = mrr
	if prevMrr > 0 {
		metrics.MRRChange = (mrr - prevMrr) / prevMrr * 100
	}

	// Daily signups
	r.db.QueryRow(ctx, `SELECT COUNT(*) FROM users WHERE created_at >= $1`, startOfDay).Scan(&metrics.DailySignups)

	// Daily revenue
	r.db.QueryRow(ctx, `
		SELECT COALESCE(SUM(amount), 0)
		FROM payments
		WHERE status = 'confirmed' AND paid_at >= $1
	`, startOfDay).Scan(&metrics.DailyRevenue)

	// Revenue history (last 30 days, grouped by week)
	revenueRows, err := r.db.Query(ctx, `
		SELECT
			TO_CHAR(DATE_TRUNC('week', paid_at), 'DD/MM') as week,
			COALESCE(SUM(amount), 0) as revenue
		FROM payments
		WHERE status = 'confirmed' AND paid_at >= NOW() - INTERVAL '30 days'
		GROUP BY DATE_TRUNC('week', paid_at)
		ORDER BY DATE_TRUNC('week', paid_at)
	`)
	if err == nil {
		defer revenueRows.Close()
		for revenueRows.Next() {
			var point model.RevenuePoint
			revenueRows.Scan(&point.Date, &point.Revenue)
			metrics.RevenueHistory = append(metrics.RevenueHistory, point)
		}
	}

	// Signups history (last 7 days)
	signupsRows, err := r.db.Query(ctx, `
		SELECT
			TO_CHAR(DATE_TRUNC('day', created_at), 'Dy') as day,
			COUNT(*) as signups
		FROM users
		WHERE created_at >= NOW() - INTERVAL '7 days'
		GROUP BY DATE_TRUNC('day', created_at)
		ORDER BY DATE_TRUNC('day', created_at)
	`)
	if err == nil {
		defer signupsRows.Close()
		for signupsRows.Next() {
			var point model.SignupsPoint
			signupsRows.Scan(&point.Date, &point.Signups)
			metrics.SignupsHistory = append(metrics.SignupsHistory, point)
		}
	}

	return metrics, nil
}

// GetRevenueData retrieves detailed revenue analytics
func (r *AdminRepository) GetRevenueData(ctx context.Context, period string) (*model.AdminRevenueData, error) {
	data := &model.AdminRevenueData{}

	// Calculate period filter
	var periodDays int
	switch period {
	case "12m":
		periodDays = 365
	case "all":
		periodDays = 3650 // ~10 years
	default:
		periodDays = 180 // 6m
	}

	// Get MRR and ARR
	var mrr float64
	r.db.QueryRow(ctx, `
		SELECT COALESCE(SUM(
			CASE
				WHEN billing_cycle = 'yearly' THEN amount / 12
				ELSE amount
			END
		), 0)
		FROM subscriptions
		WHERE status = 'active'
	`).Scan(&mrr)

	data.MRR = mrr
	data.ARR = mrr * 12

	// Total revenue
	r.db.QueryRow(ctx, `
		SELECT COALESCE(SUM(amount), 0)
		FROM payments
		WHERE status = 'confirmed' AND paid_at >= NOW() - INTERVAL '%d days'
	`, periodDays).Scan(&data.TotalRevenue)

	// Average revenue per user
	var premiumCount int
	r.db.QueryRow(ctx, `SELECT COUNT(*) FROM users WHERE is_premium = true`).Scan(&premiumCount)
	if premiumCount > 0 {
		data.AvgRevenuePerUser = data.TotalRevenue / float64(premiumCount)
	}

	// Churn rate (canceled subscriptions / total subscriptions in period)
	var canceledCount, totalSubs int
	r.db.QueryRow(ctx, `SELECT COUNT(*) FROM subscriptions WHERE canceled_at >= NOW() - INTERVAL '30 days'`).Scan(&canceledCount)
	r.db.QueryRow(ctx, `SELECT COUNT(*) FROM subscriptions`).Scan(&totalSubs)
	if totalSubs > 0 {
		data.ChurnRate = float64(canceledCount) / float64(totalSubs) * 100
	}

	// LTV = ARPU / Churn Rate (simplified)
	if data.ChurnRate > 0 {
		data.LTV = data.AvgRevenuePerUser / (data.ChurnRate / 100)
	} else {
		data.LTV = data.AvgRevenuePerUser * 12 // If no churn, assume 12 months
	}

	// Revenue by plan
	planRows, _ := r.db.Query(ctx, `
		SELECT
			CASE WHEN billing_cycle = 'yearly' THEN 'Anual' ELSE 'Mensal' END as plan,
			COALESCE(SUM(amount), 0) as revenue,
			COUNT(*) as users
		FROM subscriptions
		WHERE status = 'active'
		GROUP BY billing_cycle
	`)
	if planRows != nil {
		defer planRows.Close()
		for planRows.Next() {
			var point model.RevenuePlanPoint
			planRows.Scan(&point.Plan, &point.Revenue, &point.Users)
			data.RevenueByPlan = append(data.RevenueByPlan, point)
		}
	}

	// Revenue by payment method
	methodRows, _ := r.db.Query(ctx, `
		SELECT
			COALESCE(payment_method, 'pix') as method,
			COALESCE(SUM(amount), 0) as revenue,
			COUNT(*) as count
		FROM payments
		WHERE status = 'confirmed' AND paid_at >= NOW() - INTERVAL '%d days'
		GROUP BY payment_method
	`, periodDays)
	if methodRows != nil {
		defer methodRows.Close()
		for methodRows.Next() {
			var point model.RevenueMethodPoint
			methodRows.Scan(&point.Method, &point.Revenue, &point.Count)
			data.RevenueByMethod = append(data.RevenueByMethod, point)
		}
	}

	// Top customers
	topRows, _ := r.db.Query(ctx, `
		SELECT
			COALESCE(u.name, 'Unknown') as name,
			u.email,
			COALESCE(SUM(p.amount), 0) as total_spent,
			MIN(p.created_at) as since
		FROM users u
		JOIN payments p ON u.id = p.user_id
		WHERE p.status = 'confirmed'
		GROUP BY u.id, u.name, u.email
		ORDER BY total_spent DESC
		LIMIT 5
	`)
	if topRows != nil {
		defer topRows.Close()
		for topRows.Next() {
			var customer model.TopCustomer
			topRows.Scan(&customer.Name, &customer.Email, &customer.TotalSpent, &customer.Since)
			data.TopCustomers = append(data.TopCustomers, customer)
		}
	}

	return data, nil
}

// GetUsageData retrieves usage analytics
func (r *AdminRepository) GetUsageData(ctx context.Context, period string) (*model.AdminUsageData, error) {
	data := &model.AdminUsageData{}

	var periodDays int
	switch period {
	case "30d":
		periodDays = 30
	case "90d":
		periodDays = 90
	default:
		periodDays = 7
	}

	// Total operations
	r.db.QueryRow(ctx, `
		SELECT COUNT(*) FROM jobs WHERE created_at >= NOW() - INTERVAL '%d days'
	`, periodDays).Scan(&data.TotalOperations)

	// Total files processed
	r.db.QueryRow(ctx, `
		SELECT COUNT(*) FROM files WHERE created_at >= NOW() - INTERVAL '%d days'
	`, periodDays).Scan(&data.TotalFilesProcessed)

	// Total storage used (in GB)
	var storageBytes int64
	r.db.QueryRow(ctx, `SELECT COALESCE(SUM(size_bytes), 0) FROM files`).Scan(&storageBytes)
	data.TotalStorageUsed = float64(storageBytes) / (1024 * 1024 * 1024)

	// Average processing time
	r.db.QueryRow(ctx, `
		SELECT COALESCE(AVG(EXTRACT(EPOCH FROM (completed_at - started_at))), 0)
		FROM jobs
		WHERE status = 'completed' AND started_at IS NOT NULL AND completed_at IS NOT NULL
		AND created_at >= NOW() - INTERVAL '%d days'
	`, periodDays).Scan(&data.AvgProcessingTime)

	// Tool usage
	toolRows, _ := r.db.Query(ctx, `
		SELECT
			type as tool,
			COUNT(*) as count
		FROM jobs
		WHERE created_at >= NOW() - INTERVAL '%d days'
		GROUP BY type
		ORDER BY count DESC
	`, periodDays)
	if toolRows != nil {
		defer toolRows.Close()
		var totalOps int
		var tools []model.ToolUsagePoint
		for toolRows.Next() {
			var point model.ToolUsagePoint
			toolRows.Scan(&point.Tool, &point.Count)
			totalOps += point.Count
			tools = append(tools, point)
		}
		// Calculate percentages
		for i := range tools {
			if totalOps > 0 {
				tools[i].Percentage = float64(tools[i].Count) / float64(totalOps) * 100
			}
		}
		data.ToolUsage = tools
	}

	// Hourly distribution
	hourRows, _ := r.db.Query(ctx, `
		SELECT
			TO_CHAR(created_at, 'HH24') || 'h' as hour,
			COUNT(*) as operations
		FROM jobs
		WHERE created_at >= NOW() - INTERVAL '%d days'
		GROUP BY TO_CHAR(created_at, 'HH24')
		ORDER BY TO_CHAR(created_at, 'HH24')
	`, periodDays)
	if hourRows != nil {
		defer hourRows.Close()
		for hourRows.Next() {
			var point model.HourlyDistributionPoint
			hourRows.Scan(&point.Hour, &point.Operations)
			data.HourlyDistribution = append(data.HourlyDistribution, point)
		}
	}

	// Processing stats
	var successCount, failedCount int
	r.db.QueryRow(ctx, `SELECT COUNT(*) FROM jobs WHERE status = 'completed' AND created_at >= NOW() - INTERVAL '%d days'`, periodDays).Scan(&successCount)
	r.db.QueryRow(ctx, `SELECT COUNT(*) FROM jobs WHERE status = 'failed' AND created_at >= NOW() - INTERVAL '%d days'`, periodDays).Scan(&failedCount)

	total := successCount + failedCount
	if total > 0 {
		data.ProcessingStats.Success = float64(successCount) / float64(total) * 100
		data.ProcessingStats.Failed = float64(failedCount) / float64(total) * 100
	}
	data.ProcessingStats.AvgTime = data.AvgProcessingTime

	// Peak hour
	r.db.QueryRow(ctx, `
		SELECT TO_CHAR(created_at, 'HH24') || 'h'
		FROM jobs
		WHERE created_at >= NOW() - INTERVAL '%d days'
		GROUP BY TO_CHAR(created_at, 'HH24')
		ORDER BY COUNT(*) DESC
		LIMIT 1
	`, periodDays).Scan(&data.ProcessingStats.PeakHour)

	// Top users by usage
	userRows, _ := r.db.Query(ctx, `
		SELECT
			COALESCE(u.name, 'Unknown') as name,
			u.email,
			COUNT(j.id) as operations,
			CASE WHEN u.is_premium THEN 'premium' ELSE 'free' END as plan
		FROM users u
		JOIN jobs j ON u.id = j.user_id
		WHERE j.created_at >= NOW() - INTERVAL '%d days'
		GROUP BY u.id, u.name, u.email, u.is_premium
		ORDER BY operations DESC
		LIMIT 5
	`, periodDays)
	if userRows != nil {
		defer userRows.Close()
		for userRows.Next() {
			var user model.TopUserUsage
			userRows.Scan(&user.Name, &user.Email, &user.Operations, &user.Plan)
			data.TopUsers = append(data.TopUsers, user)
		}
	}

	return data, nil
}

// ===========================================
// Payments
// ===========================================

// ListPayments retrieves payment records with filtering
func (r *AdminRepository) ListPayments(ctx context.Context, params *model.AdminListParams, statusFilter, methodFilter string) ([]*model.AdminPayment, int, error) {
	conditions := []string{}
	args := []interface{}{}
	argIdx := 1

	if params.Search != "" {
		conditions = append(conditions, fmt.Sprintf("(u.email ILIKE $%d OR u.name ILIKE $%d OR p.asaas_payment_id ILIKE $%d)", argIdx, argIdx, argIdx))
		args = append(args, "%"+params.Search+"%")
		argIdx++
	}

	if statusFilter != "" && statusFilter != "all" {
		conditions = append(conditions, fmt.Sprintf("p.status = $%d", argIdx))
		args = append(args, statusFilter)
		argIdx++
	}

	if methodFilter != "" && methodFilter != "all" {
		conditions = append(conditions, fmt.Sprintf("p.payment_method = $%d", argIdx))
		args = append(args, methodFilter)
		argIdx++
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	// Count
	countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM payments p LEFT JOIN users u ON p.user_id = u.id %s`, whereClause)
	var total int
	r.db.QueryRow(ctx, countQuery, args...).Scan(&total)

	// Query
	query := fmt.Sprintf(`
		SELECT
			p.id, p.user_id, u.name, u.email, p.amount, p.status,
			COALESCE(p.payment_method, 'pix') as method,
			COALESCE(p.asaas_payment_id, '') as asaas_id,
			p.created_at, p.paid_at, COALESCE(p.description, '') as description
		FROM payments p
		LEFT JOIN users u ON p.user_id = u.id
		%s
		ORDER BY p.created_at DESC
		LIMIT $%d OFFSET $%d
	`, whereClause, argIdx, argIdx+1)

	args = append(args, params.PageSize, params.GetOffset())

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to query payments: %w", err)
	}
	defer rows.Close()

	var payments []*model.AdminPayment
	for rows.Next() {
		var p model.AdminPayment
		if err := rows.Scan(
			&p.ID, &p.UserID, &p.UserName, &p.UserEmail, &p.Amount, &p.Status,
			&p.Method, &p.AsaasID, &p.CreatedAt, &p.PaidAt, &p.Description,
		); err != nil {
			return nil, 0, fmt.Errorf("failed to scan payment: %w", err)
		}
		payments = append(payments, &p)
	}

	return payments, total, nil
}

// ===========================================
// Subscriptions
// ===========================================

// ListSubscriptions retrieves subscription records with filtering
func (r *AdminRepository) ListSubscriptions(ctx context.Context, params *model.AdminListParams, statusFilter, cycleFilter string) ([]*model.AdminSubscription, int, error) {
	conditions := []string{}
	args := []interface{}{}
	argIdx := 1

	if params.Search != "" {
		conditions = append(conditions, fmt.Sprintf("(u.email ILIKE $%d OR u.name ILIKE $%d OR s.asaas_subscription_id ILIKE $%d)", argIdx, argIdx, argIdx))
		args = append(args, "%"+params.Search+"%")
		argIdx++
	}

	if statusFilter != "" && statusFilter != "all" {
		conditions = append(conditions, fmt.Sprintf("s.status = $%d", argIdx))
		args = append(args, statusFilter)
		argIdx++
	}

	if cycleFilter != "" && cycleFilter != "all" {
		conditions = append(conditions, fmt.Sprintf("s.billing_cycle = $%d", argIdx))
		args = append(args, cycleFilter)
		argIdx++
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	// Count
	countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM subscriptions s LEFT JOIN users u ON s.user_id = u.id %s`, whereClause)
	var total int
	r.db.QueryRow(ctx, countQuery, args...).Scan(&total)

	// Query
	query := fmt.Sprintf(`
		SELECT
			s.id, s.user_id, u.name, u.email, s.plan,
			COALESCE(s.billing_cycle, 'monthly') as billing_cycle,
			s.status, COALESCE(s.amount, 0) as amount,
			s.created_at, s.current_period_end, s.canceled_at,
			COALESCE(s.asaas_subscription_id, '') as asaas_subscription_id
		FROM subscriptions s
		LEFT JOIN users u ON s.user_id = u.id
		%s
		ORDER BY s.created_at DESC
		LIMIT $%d OFFSET $%d
	`, whereClause, argIdx, argIdx+1)

	args = append(args, params.PageSize, params.GetOffset())

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to query subscriptions: %w", err)
	}
	defer rows.Close()

	var subs []*model.AdminSubscription
	for rows.Next() {
		var s model.AdminSubscription
		if err := rows.Scan(
			&s.ID, &s.UserID, &s.UserName, &s.UserEmail, &s.Plan,
			&s.BillingCycle, &s.Status, &s.Amount,
			&s.StartedAt, &s.CurrentPeriodEnd, &s.CanceledAt,
			&s.AsaasSubscriptionID,
		); err != nil {
			return nil, 0, fmt.Errorf("failed to scan subscription: %w", err)
		}
		subs = append(subs, &s)
	}

	return subs, total, nil
}

// ===========================================
// Audit Logs
// ===========================================

// CreateAuditLog creates a new audit log entry
func (r *AdminRepository) CreateAuditLog(ctx context.Context, log *model.AuditLogCreate) error {
	query := `
		INSERT INTO audit_logs (action, severity, user_id, ip_address, user_agent, details)
		VALUES ($1, $2, $3, $4, $5, $6)
	`
	_, err := r.db.Exec(ctx, query, log.Action, log.Severity, log.UserID, log.IPAddress, log.UserAgent, log.Details)
	if err != nil {
		return fmt.Errorf("failed to create audit log: %w", err)
	}
	return nil
}

// ListAuditLogs retrieves audit log entries with filtering
func (r *AdminRepository) ListAuditLogs(ctx context.Context, params *model.AdminListParams, actionFilter, severityFilter string) ([]*model.AuditLog, int, error) {
	conditions := []string{}
	args := []interface{}{}
	argIdx := 1

	if params.Search != "" {
		conditions = append(conditions, fmt.Sprintf("(u.email ILIKE $%d OR u.name ILIKE $%d OR a.details ILIKE $%d OR a.ip_address::text ILIKE $%d)", argIdx, argIdx, argIdx, argIdx))
		args = append(args, "%"+params.Search+"%")
		argIdx++
	}

	if actionFilter != "" && actionFilter != "all" {
		conditions = append(conditions, fmt.Sprintf("a.action = $%d", argIdx))
		args = append(args, actionFilter)
		argIdx++
	}

	if severityFilter != "" && severityFilter != "all" {
		conditions = append(conditions, fmt.Sprintf("a.severity = $%d", argIdx))
		args = append(args, severityFilter)
		argIdx++
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	// Count
	countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM audit_logs a LEFT JOIN users u ON a.user_id = u.id %s`, whereClause)
	var total int
	r.db.QueryRow(ctx, countQuery, args...).Scan(&total)

	// Query
	query := fmt.Sprintf(`
		SELECT
			a.id, a.action, a.severity, a.user_id, u.name, u.email,
			COALESCE(a.ip_address::text, '') as ip_address,
			COALESCE(a.user_agent, '') as user_agent,
			COALESCE(a.details, '') as details,
			a.created_at
		FROM audit_logs a
		LEFT JOIN users u ON a.user_id = u.id
		%s
		ORDER BY a.created_at DESC
		LIMIT $%d OFFSET $%d
	`, whereClause, argIdx, argIdx+1)

	args = append(args, params.PageSize, params.GetOffset())

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to query audit logs: %w", err)
	}
	defer rows.Close()

	var logs []*model.AuditLog
	for rows.Next() {
		var l model.AuditLog
		if err := rows.Scan(
			&l.ID, &l.Action, &l.Severity, &l.UserID, &l.UserName, &l.UserEmail,
			&l.IPAddress, &l.UserAgent, &l.Details, &l.CreatedAt,
		); err != nil {
			return nil, 0, fmt.Errorf("failed to scan audit log: %w", err)
		}
		logs = append(logs, &l)
	}

	return logs, total, nil
}
