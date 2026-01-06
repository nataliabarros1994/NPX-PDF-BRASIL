package payment

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const (
	asaasSandboxURL    = "https://sandbox.asaas.com/api/v3"
	asaasProductionURL = "https://api.asaas.com/v3"
)

// AsaasClient handles communication with ASAAS API
type AsaasClient struct {
	apiKey     string
	baseURL    string
	httpClient *http.Client
}

// NewAsaasClient creates a new ASAAS API client
func NewAsaasClient(apiKey string, sandbox bool) *AsaasClient {
	baseURL := asaasProductionURL
	if sandbox {
		baseURL = asaasSandboxURL
	}

	return &AsaasClient{
		apiKey:  apiKey,
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// Customer represents an ASAAS customer
type Customer struct {
	ID                  string `json:"id,omitempty"`
	Name                string `json:"name"`
	Email               string `json:"email"`
	CpfCnpj             string `json:"cpfCnpj,omitempty"`
	Phone               string `json:"phone,omitempty"`
	ExternalReference   string `json:"externalReference,omitempty"`
	NotificationDisabled bool   `json:"notificationDisabled,omitempty"`
}

// Subscription represents an ASAAS subscription
type Subscription struct {
	ID                string  `json:"id,omitempty"`
	Customer          string  `json:"customer"`
	BillingType       string  `json:"billingType"` // BOLETO, CREDIT_CARD, PIX
	Value             float64 `json:"value"`
	NextDueDate       string  `json:"nextDueDate"`
	Cycle             string  `json:"cycle"`             // WEEKLY, BIWEEKLY, MONTHLY, QUARTERLY, SEMIANNUALLY, YEARLY
	Description       string  `json:"description"`
	ExternalReference string  `json:"externalReference,omitempty"`
	Status            string  `json:"status,omitempty"` // ACTIVE, INACTIVE, EXPIRED
}

// Payment represents an ASAAS payment
type Payment struct {
	ID                string  `json:"id,omitempty"`
	Customer          string  `json:"customer"`
	BillingType       string  `json:"billingType"`
	Value             float64 `json:"value"`
	DueDate           string  `json:"dueDate"`
	Description       string  `json:"description"`
	ExternalReference string  `json:"externalReference,omitempty"`
	Status            string  `json:"status,omitempty"`
	InvoiceURL        string  `json:"invoiceUrl,omitempty"`
	BankSlipURL       string  `json:"bankSlipUrl,omitempty"`
	PixQrCode         string  `json:"pixQrCode,omitempty"`
	PixCopyAndPaste   string  `json:"pixCopyAndPaste,omitempty"`
}

// CreateCustomer creates a new customer in ASAAS
func (c *AsaasClient) CreateCustomer(ctx context.Context, customer *Customer) (*Customer, error) {
	resp, err := c.doRequest(ctx, "POST", "/customers", customer)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		return nil, c.parseError(resp)
	}

	var result Customer
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &result, nil
}

// GetCustomer retrieves a customer by ID
func (c *AsaasClient) GetCustomer(ctx context.Context, id string) (*Customer, error) {
	resp, err := c.doRequest(ctx, "GET", "/customers/"+id, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, c.parseError(resp)
	}

	var result Customer
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &result, nil
}

// FindCustomerByEmail finds a customer by email
func (c *AsaasClient) FindCustomerByEmail(ctx context.Context, email string) (*Customer, error) {
	resp, err := c.doRequest(ctx, "GET", "/customers?email="+email, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, c.parseError(resp)
	}

	var result struct {
		Data []Customer `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	if len(result.Data) == 0 {
		return nil, nil
	}

	return &result.Data[0], nil
}

// CreateSubscription creates a new subscription
func (c *AsaasClient) CreateSubscription(ctx context.Context, sub *Subscription) (*Subscription, error) {
	resp, err := c.doRequest(ctx, "POST", "/subscriptions", sub)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		return nil, c.parseError(resp)
	}

	var result Subscription
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &result, nil
}

// GetSubscription retrieves a subscription by ID
func (c *AsaasClient) GetSubscription(ctx context.Context, id string) (*Subscription, error) {
	resp, err := c.doRequest(ctx, "GET", "/subscriptions/"+id, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, c.parseError(resp)
	}

	var result Subscription
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &result, nil
}

// CancelSubscription cancels a subscription
func (c *AsaasClient) CancelSubscription(ctx context.Context, id string) error {
	resp, err := c.doRequest(ctx, "DELETE", "/subscriptions/"+id, nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNoContent {
		return c.parseError(resp)
	}

	return nil
}

// GetSubscriptionPayments gets payments for a subscription
func (c *AsaasClient) GetSubscriptionPayments(ctx context.Context, subscriptionID string) ([]Payment, error) {
	resp, err := c.doRequest(ctx, "GET", "/subscriptions/"+subscriptionID+"/payments", nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, c.parseError(resp)
	}

	var result struct {
		Data []Payment `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return result.Data, nil
}

// CreatePixPayment creates a one-time PIX payment
func (c *AsaasClient) CreatePixPayment(ctx context.Context, payment *Payment) (*Payment, error) {
	payment.BillingType = "PIX"
	resp, err := c.doRequest(ctx, "POST", "/payments", payment)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		return nil, c.parseError(resp)
	}

	var result Payment
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &result, nil
}

// GetPixQRCode retrieves PIX QR code for a payment
func (c *AsaasClient) GetPixQRCode(ctx context.Context, paymentID string) (*PixQRCode, error) {
	resp, err := c.doRequest(ctx, "GET", "/payments/"+paymentID+"/pixQrCode", nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, c.parseError(resp)
	}

	var result PixQRCode
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &result, nil
}

// PixQRCode represents PIX QR code data
type PixQRCode struct {
	EncodedImage string `json:"encodedImage"` // Base64 QR code image
	Payload      string `json:"payload"`      // PIX copy-paste code
	ExpirationDate string `json:"expirationDate"`
}

func (c *AsaasClient) doRequest(ctx context.Context, method, path string, body interface{}) (*http.Response, error) {
	var bodyReader io.Reader
	if body != nil {
		jsonBody, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal request body: %w", err)
		}
		bodyReader = bytes.NewReader(jsonBody)
	}

	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, bodyReader)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("access_token", c.apiKey)

	return c.httpClient.Do(req)
}

func (c *AsaasClient) parseError(resp *http.Response) error {
	body, _ := io.ReadAll(resp.Body)

	var apiError struct {
		Errors []struct {
			Code        string `json:"code"`
			Description string `json:"description"`
		} `json:"errors"`
	}

	if err := json.Unmarshal(body, &apiError); err != nil {
		return fmt.Errorf("ASAAS API error: status %d, body: %s", resp.StatusCode, string(body))
	}

	if len(apiError.Errors) > 0 {
		return fmt.Errorf("ASAAS API error: %s - %s", apiError.Errors[0].Code, apiError.Errors[0].Description)
	}

	return fmt.Errorf("ASAAS API error: status %d", resp.StatusCode)
}
