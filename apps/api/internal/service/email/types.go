package email

// WelcomeData contains data for welcome email template
type WelcomeData struct {
	Name    string
	BaseURL string
}

// PasswordResetData contains data for password reset email template
type PasswordResetData struct {
	Name     string
	ResetURL string
}

// PaymentConfirmedData contains data for payment confirmation email template
type PaymentConfirmedData struct {
	Name          string
	Amount        string
	Plan          string
	PaymentMethod string
	DashboardURL  string
}

// SubscriptionCanceledData contains data for subscription cancellation email template
type SubscriptionCanceledData struct {
	Name      string
	ExpiresAt string
	BaseURL   string
}

// PaymentFailedData contains data for payment failure email template
type PaymentFailedData struct {
	Name       string
	RetryURL   string
	SupportURL string
}
