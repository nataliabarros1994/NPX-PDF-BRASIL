package handler

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"github.com/pdfbrasil/api/internal/config"
	"github.com/pdfbrasil/api/internal/service/payment"
	"github.com/pdfbrasil/api/pkg/response"
)

// PaymentHandler handles payment-related endpoints
type PaymentHandler struct {
	paymentService *payment.Service
	cfg            *config.Config
}

// NewPaymentHandler creates a new payment handler
func NewPaymentHandler(paymentService *payment.Service, cfg *config.Config) *PaymentHandler {
	return &PaymentHandler{
		paymentService: paymentService,
		cfg:            cfg,
	}
}

// CheckoutRequest represents a checkout request
type CheckoutRequest struct {
	Plan        string `json:"plan"`         // "monthly" or "yearly"
	BillingType string `json:"billing_type"` // "PIX", "CREDIT_CARD", "BOLETO"
	CpfCnpj     string `json:"cpf_cnpj,omitempty"`
}

// Checkout creates a checkout session for subscription
func (h *PaymentHandler) Checkout(c *fiber.Ctx) error {
	// Get user ID from context (set by auth middleware)
	userID, ok := c.Locals("userID").(uuid.UUID)
	if !ok {
		return response.Unauthorized(c, "Authentication required")
	}

	var req CheckoutRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, "Invalid request body")
	}

	// Validate plan
	if req.Plan != "monthly" && req.Plan != "yearly" {
		return response.ValidationError(c, map[string]string{
			"plan": "Plan must be 'monthly' or 'yearly'",
		})
	}

	// Validate billing type
	if req.BillingType == "" {
		req.BillingType = "PIX" // Default to PIX
	}
	if req.BillingType != "PIX" && req.BillingType != "CREDIT_CARD" && req.BillingType != "BOLETO" {
		return response.ValidationError(c, map[string]string{
			"billing_type": "Billing type must be 'PIX', 'CREDIT_CARD', or 'BOLETO'",
		})
	}

	// Create checkout
	checkoutReq := payment.CheckoutRequest{
		UserID:      userID,
		Plan:        req.Plan,
		BillingType: req.BillingType,
		CpfCnpj:     req.CpfCnpj,
	}

	result, err := h.paymentService.CreateCheckout(c.Context(), checkoutReq)
	if err != nil {
		// Don't expose internal error details to users
		// Log the actual error in production logging system
		return response.InternalError(c, "Failed to create checkout. Please try again.")
	}

	return response.OK(c, result)
}

// GetSubscription returns the user's subscription status
func (h *PaymentHandler) GetSubscription(c *fiber.Ctx) error {
	// Get user ID from context
	userID, ok := c.Locals("userID").(uuid.UUID)
	if !ok {
		return response.Unauthorized(c, "Authentication required")
	}

	status, err := h.paymentService.GetSubscriptionStatus(c.Context(), userID)
	if err != nil {
		return response.InternalError(c, "Failed to get subscription status")
	}

	return response.OK(c, status)
}

// CancelSubscription cancels the user's subscription
func (h *PaymentHandler) CancelSubscription(c *fiber.Ctx) error {
	// Get user ID from context
	userID, ok := c.Locals("userID").(uuid.UUID)
	if !ok {
		return response.Unauthorized(c, "Authentication required")
	}

	err := h.paymentService.CancelSubscription(c.Context(), userID)
	if err != nil {
		if err == payment.ErrSubscriptionNotFound {
			return response.NotFound(c, "No active subscription found")
		}
		return response.InternalError(c, "Failed to cancel subscription")
	}

	return response.OK(c, map[string]string{
		"message": "Subscription cancelled successfully",
	})
}

// Webhook handles ASAAS webhook events
func (h *PaymentHandler) Webhook(c *fiber.Ctx) error {
	// SECURITY: Always require webhook signature verification in production
	// Reject webhooks if no key is configured in production environment
	if h.cfg.Environment == "production" && h.cfg.Payment.AsaasWebhookKey == "" {
		// Log this as a critical configuration error
		return c.SendStatus(fiber.StatusServiceUnavailable)
	}

	// Verify webhook signature - use asaas-access-token header
	signature := c.Get("asaas-access-token")
	if !h.verifyWebhookSignature(c.Body(), signature) {
		// Don't reveal why it failed - just reject
		return c.SendStatus(fiber.StatusForbidden)
	}

	var event payment.WebhookEvent
	if err := c.BodyParser(&event); err != nil {
		return c.SendStatus(fiber.StatusBadRequest)
	}

	// Process webhook event
	if err := h.paymentService.HandleWebhook(c.Context(), event); err != nil {
		// Log error but return 200 to prevent ASAAS retries
		// In production, would use proper logging
		return c.SendStatus(fiber.StatusOK)
	}

	return c.SendStatus(fiber.StatusOK)
}

func (h *PaymentHandler) verifyWebhookSignature(body []byte, signature string) bool {
	// In development without key, allow but log warning
	if h.cfg.Payment.AsaasWebhookKey == "" {
		if h.cfg.Environment == "development" {
			// Allow in development for testing, but this should never happen in production
			return true
		}
		// In production, this should have been caught earlier
		return false
	}

	// Require signature to be present
	if signature == "" {
		return false
	}

	mac := hmac.New(sha256.New, []byte(h.cfg.Payment.AsaasWebhookKey))
	mac.Write(body)
	expectedMAC := hex.EncodeToString(mac.Sum(nil))

	return hmac.Equal([]byte(signature), []byte(expectedMAC))
}
