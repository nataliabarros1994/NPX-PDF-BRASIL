package payment

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/pdfbrasil/api/internal/config"
	"github.com/pdfbrasil/api/internal/repository/postgres"
	"github.com/pdfbrasil/api/internal/service/email"
)

var (
	ErrCustomerNotFound     = errors.New("customer not found")
	ErrSubscriptionNotFound = errors.New("subscription not found")
	ErrPaymentFailed        = errors.New("payment failed")
)

// Pricing constants
const (
	MonthlyPriceReais = 9.90
	YearlyPriceReais  = 79.90
)

// Service handles payment operations
type Service struct {
	asaas        *AsaasClient
	userRepo     *postgres.UserRepository
	emailService *email.Service
	cfg          *config.Config
}

// NewService creates a new payment service
func NewService(cfg *config.Config, userRepo *postgres.UserRepository, emailService *email.Service) *Service {
	sandbox := cfg.Environment != "production"
	asaasClient := NewAsaasClient(cfg.Payment.AsaasAPIKey, sandbox)

	return &Service{
		asaas:        asaasClient,
		userRepo:     userRepo,
		emailService: emailService,
		cfg:          cfg,
	}
}

// CheckoutRequest represents a checkout request
type CheckoutRequest struct {
	UserID      uuid.UUID `json:"user_id"`
	Plan        string    `json:"plan"` // "monthly" or "yearly"
	BillingType string    `json:"billing_type"` // "PIX", "CREDIT_CARD", "BOLETO"
	CpfCnpj     string    `json:"cpf_cnpj,omitempty"`
}

// CheckoutResponse represents a checkout response
type CheckoutResponse struct {
	PaymentID     string  `json:"payment_id"`
	SubscriptionID string `json:"subscription_id,omitempty"`
	Status        string  `json:"status"`
	Value         float64 `json:"value"`
	DueDate       string  `json:"due_date"`
	InvoiceURL    string  `json:"invoice_url,omitempty"`
	PixQRCode     string  `json:"pix_qr_code,omitempty"`
	PixCopyPaste  string  `json:"pix_copy_paste,omitempty"`
	BoletoURL     string  `json:"boleto_url,omitempty"`
}

// CreateCheckout creates a checkout session for subscription
func (s *Service) CreateCheckout(ctx context.Context, req CheckoutRequest) (*CheckoutResponse, error) {
	// Get user
	user, err := s.userRepo.GetByID(ctx, req.UserID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}
	if user == nil {
		return nil, errors.New("user not found")
	}

	// Find or create ASAAS customer
	customer, err := s.asaas.FindCustomerByEmail(ctx, user.Email)
	if err != nil {
		return nil, fmt.Errorf("failed to find customer: %w", err)
	}

	if customer == nil {
		// Create new customer
		name := user.Email
		if user.Name != nil {
			name = *user.Name
		}

		customer, err = s.asaas.CreateCustomer(ctx, &Customer{
			Name:              name,
			Email:             user.Email,
			CpfCnpj:           req.CpfCnpj,
			ExternalReference: req.UserID.String(),
		})
		if err != nil {
			return nil, fmt.Errorf("failed to create customer: %w", err)
		}
	}

	// Determine price and cycle
	var value float64
	var cycle string
	switch req.Plan {
	case "yearly":
		value = YearlyPriceReais
		cycle = "YEARLY"
	default:
		value = MonthlyPriceReais
		cycle = "MONTHLY"
	}

	// Set billing type
	billingType := "PIX" // Default to PIX
	if req.BillingType != "" {
		billingType = req.BillingType
	}

	// Create subscription
	nextDueDate := time.Now().Add(24 * time.Hour).Format("2006-01-02")

	subscription, err := s.asaas.CreateSubscription(ctx, &Subscription{
		Customer:          customer.ID,
		BillingType:       billingType,
		Value:             value,
		NextDueDate:       nextDueDate,
		Cycle:             cycle,
		Description:       "PDF Brasil Premium - " + req.Plan,
		ExternalReference: req.UserID.String(),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create subscription: %w", err)
	}

	// Get the first payment for this subscription
	payments, err := s.asaas.GetSubscriptionPayments(ctx, subscription.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to get subscription payments: %w", err)
	}

	response := &CheckoutResponse{
		SubscriptionID: subscription.ID,
		Status:         subscription.Status,
		Value:          value,
		DueDate:        nextDueDate,
	}

	if len(payments) > 0 {
		payment := payments[0]
		response.PaymentID = payment.ID
		response.InvoiceURL = payment.InvoiceURL

		// Get PIX QR code if billing type is PIX
		if billingType == "PIX" {
			pixQR, err := s.asaas.GetPixQRCode(ctx, payment.ID)
			if err == nil && pixQR != nil {
				response.PixQRCode = pixQR.EncodedImage
				response.PixCopyPaste = pixQR.Payload
			}
		}

		if billingType == "BOLETO" {
			response.BoletoURL = payment.BankSlipURL
		}
	}

	// Update user with ASAAS customer ID
	if err := s.userRepo.UpdateAsaasCustomerID(ctx, req.UserID, customer.ID); err != nil {
		// Log but don't fail
		fmt.Printf("Warning: failed to update user with ASAAS customer ID: %v\n", err)
	}

	return response, nil
}

// GetSubscriptionStatus gets the current subscription status for a user
func (s *Service) GetSubscriptionStatus(ctx context.Context, userID uuid.UUID) (*SubscriptionStatus, error) {
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}
	if user == nil {
		return nil, errors.New("user not found")
	}

	status := &SubscriptionStatus{
		IsPremium: user.IsPremium,
		Plan:      "free",
	}

	if user.AsaasCustomerID == nil || *user.AsaasCustomerID == "" {
		return status, nil
	}

	// Find active subscription
	// Note: ASAAS doesn't have a direct "get subscriptions by customer" endpoint,
	// so we'd need to store subscription ID in our database
	if user.AsaasSubscriptionID != nil && *user.AsaasSubscriptionID != "" {
		sub, err := s.asaas.GetSubscription(ctx, *user.AsaasSubscriptionID)
		if err == nil && sub != nil {
			status.SubscriptionID = sub.ID
			status.Status = sub.Status
			status.NextBillingDate = sub.NextDueDate
			status.Value = sub.Value

			if sub.Cycle == "YEARLY" {
				status.Plan = "yearly"
			} else {
				status.Plan = "monthly"
			}

			status.IsPremium = sub.Status == "ACTIVE"
		}
	}

	return status, nil
}

// SubscriptionStatus represents the user's subscription status
type SubscriptionStatus struct {
	IsPremium       bool    `json:"is_premium"`
	Plan            string  `json:"plan"` // "free", "monthly", "yearly"
	SubscriptionID  string  `json:"subscription_id,omitempty"`
	Status          string  `json:"status,omitempty"` // "ACTIVE", "INACTIVE", "EXPIRED"
	NextBillingDate string  `json:"next_billing_date,omitempty"`
	Value           float64 `json:"value,omitempty"`
}

// CancelSubscription cancels a user's subscription
func (s *Service) CancelSubscription(ctx context.Context, userID uuid.UUID) error {
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return fmt.Errorf("failed to get user: %w", err)
	}
	if user == nil {
		return errors.New("user not found")
	}

	if user.AsaasSubscriptionID == nil || *user.AsaasSubscriptionID == "" {
		return ErrSubscriptionNotFound
	}

	if err := s.asaas.CancelSubscription(ctx, *user.AsaasSubscriptionID); err != nil {
		return fmt.Errorf("failed to cancel subscription: %w", err)
	}

	// Update user premium status
	if err := s.userRepo.UpdatePremiumStatus(ctx, userID, false); err != nil {
		return fmt.Errorf("failed to update user premium status: %w", err)
	}

	return nil
}

// HandleWebhook processes ASAAS webhook events
func (s *Service) HandleWebhook(ctx context.Context, event WebhookEvent) error {
	switch event.Event {
	case "PAYMENT_CONFIRMED", "PAYMENT_RECEIVED":
		return s.handlePaymentConfirmed(ctx, event)
	case "PAYMENT_OVERDUE":
		return s.handlePaymentOverdue(ctx, event)
	case "SUBSCRIPTION_DELETED", "SUBSCRIPTION_EXPIRED":
		return s.handleSubscriptionCanceled(ctx, event)
	default:
		// Log unknown events but don't fail
		fmt.Printf("Unhandled webhook event: %s\n", event.Event)
		return nil
	}
}

func (s *Service) handlePaymentConfirmed(ctx context.Context, event WebhookEvent) error {
	if event.Payment == nil || event.Payment.ExternalReference == "" {
		return nil
	}

	userID, err := uuid.Parse(event.Payment.ExternalReference)
	if err != nil {
		return nil // Invalid user ID, ignore
	}

	// Get user for email
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil || user == nil {
		fmt.Printf("Warning: could not get user for payment email: %v\n", err)
	}

	// Mark user as premium
	if err := s.userRepo.UpdatePremiumStatus(ctx, userID, true); err != nil {
		return fmt.Errorf("failed to update user premium status: %w", err)
	}

	// Store subscription ID if present
	if event.Payment.Subscription != "" {
		if err := s.userRepo.UpdateAsaasSubscriptionID(ctx, userID, event.Payment.Subscription); err != nil {
			fmt.Printf("Warning: failed to update user subscription ID: %v\n", err)
		}
	}

	// Send payment confirmation email
	if user != nil && s.emailService != nil {
		plan := "Premium Mensal"
		if event.Payment.Value >= YearlyPriceReais-1 { // Account for small variations
			plan = "Premium Anual"
		}
		paymentMethod := "Pagamento Online"
		userName := ""
		if user.Name != nil {
			userName = *user.Name
		}
		go func() {
			if err := s.emailService.SendPaymentConfirmed(user.Email, userName, event.Payment.Value, plan, paymentMethod); err != nil {
				fmt.Printf("Warning: failed to send payment confirmation email: %v\n", err)
			}
		}()
	}

	return nil
}

func (s *Service) handlePaymentOverdue(ctx context.Context, event WebhookEvent) error {
	if event.Payment == nil || event.Payment.ExternalReference == "" {
		return nil
	}

	userID, err := uuid.Parse(event.Payment.ExternalReference)
	if err != nil {
		return nil
	}

	// Get user for email
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil || user == nil {
		fmt.Printf("Warning: could not get user for payment overdue email: %v\n", err)
		return nil
	}

	// Send payment failed email
	if s.emailService != nil {
		userName := ""
		if user.Name != nil {
			userName = *user.Name
		}
		go func() {
			if err := s.emailService.SendPaymentFailed(user.Email, userName); err != nil {
				fmt.Printf("Warning: failed to send payment failed email: %v\n", err)
			}
		}()
	}

	fmt.Printf("Payment overdue for user: %s\n", user.Email)
	return nil
}

func (s *Service) handleSubscriptionCanceled(ctx context.Context, event WebhookEvent) error {
	if event.Subscription == nil || event.Subscription.ExternalReference == "" {
		return nil
	}

	userID, err := uuid.Parse(event.Subscription.ExternalReference)
	if err != nil {
		return nil
	}

	// Get user for email before revoking access
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil || user == nil {
		fmt.Printf("Warning: could not get user for subscription canceled email: %v\n", err)
	}

	// Revoke premium access
	if err := s.userRepo.UpdatePremiumStatus(ctx, userID, false); err != nil {
		return fmt.Errorf("failed to revoke premium status: %w", err)
	}

	// Send subscription canceled email
	if user != nil && s.emailService != nil {
		expiresAt := time.Now().Format("02/01/2006") // Brazilian date format
		userName := ""
		if user.Name != nil {
			userName = *user.Name
		}
		go func() {
			if err := s.emailService.SendSubscriptionCanceled(user.Email, userName, expiresAt); err != nil {
				fmt.Printf("Warning: failed to send subscription canceled email: %v\n", err)
			}
		}()
	}

	return nil
}

// WebhookEvent represents an ASAAS webhook event
type WebhookEvent struct {
	Event        string                `json:"event"`
	Payment      *WebhookPayment       `json:"payment,omitempty"`
	Subscription *WebhookSubscription  `json:"subscription,omitempty"`
}

// WebhookPayment represents payment data in webhook
type WebhookPayment struct {
	ID                string  `json:"id"`
	Customer          string  `json:"customer"`
	Subscription      string  `json:"subscription,omitempty"`
	Value             float64 `json:"value"`
	Status            string  `json:"status"`
	ExternalReference string  `json:"externalReference"`
}

// WebhookSubscription represents subscription data in webhook
type WebhookSubscription struct {
	ID                string `json:"id"`
	Customer          string `json:"customer"`
	Status            string `json:"status"`
	ExternalReference string `json:"externalReference"`
}
