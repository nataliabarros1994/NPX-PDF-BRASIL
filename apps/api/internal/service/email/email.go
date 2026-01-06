package email

import (
	"bytes"
	"fmt"
	"html/template"
	"log"
	"net/smtp"

	"github.com/pdfbrasil/api/internal/config"
)

// Service provides email sending capabilities
type Service struct {
	cfg       *config.EmailConfig
	templates map[string]*template.Template
}

// NewService creates a new email service
func NewService(cfg *config.EmailConfig) *Service {
	s := &Service{
		cfg:       cfg,
		templates: make(map[string]*template.Template),
	}

	// Parse all templates
	s.parseTemplates()

	return s
}

// parseTemplates initializes all email templates
func (s *Service) parseTemplates() {
	s.templates["welcome"] = template.Must(template.New("welcome").Parse(welcomeTemplate))
	s.templates["password_reset"] = template.Must(template.New("password_reset").Parse(passwordResetTemplate))
	s.templates["payment_confirmed"] = template.Must(template.New("payment_confirmed").Parse(paymentConfirmedTemplate))
	s.templates["subscription_canceled"] = template.Must(template.New("subscription_canceled").Parse(subscriptionCanceledTemplate))
	s.templates["payment_failed"] = template.Must(template.New("payment_failed").Parse(paymentFailedTemplate))
}

// Send sends an email
func (s *Service) Send(to, subject, body string) error {
	if !s.cfg.Enabled {
		log.Printf("[EMAIL] Email disabled, would send to %s: %s", to, subject)
		return nil
	}

	from := fmt.Sprintf("%s <%s>", s.cfg.FromName, s.cfg.FromAddress)

	msg := []byte(fmt.Sprintf(
		"From: %s\r\nTo: %s\r\nSubject: %s\r\nMIME-Version: 1.0\r\nContent-Type: text/html; charset=\"UTF-8\"\r\n\r\n%s",
		from, to, subject, body,
	))

	addr := fmt.Sprintf("%s:%s", s.cfg.SMTPHost, s.cfg.SMTPPort)

	var auth smtp.Auth
	if s.cfg.SMTPUser != "" && s.cfg.SMTPPassword != "" {
		auth = smtp.PlainAuth("", s.cfg.SMTPUser, s.cfg.SMTPPassword, s.cfg.SMTPHost)
	}

	err := smtp.SendMail(addr, auth, s.cfg.FromAddress, []string{to}, msg)
	if err != nil {
		log.Printf("[EMAIL] Failed to send email to %s: %v", to, err)
		return fmt.Errorf("failed to send email: %w", err)
	}

	log.Printf("[EMAIL] Sent email to %s: %s", to, subject)
	return nil
}

// SendWelcome sends a welcome email to a new user
func (s *Service) SendWelcome(to, name string) error {
	data := WelcomeData{
		Name:    name,
		BaseURL: "https://pdfbrasil.com.br",
	}

	body, err := s.renderTemplate("welcome", data)
	if err != nil {
		return err
	}

	return s.Send(to, "Bem-vindo ao PDF Brasil!", body)
}

// SendPasswordReset sends a password reset email
func (s *Service) SendPasswordReset(to, name, resetToken string) error {
	data := PasswordResetData{
		Name:     name,
		ResetURL: fmt.Sprintf("https://pdfbrasil.com.br/reset-password?token=%s", resetToken),
	}

	body, err := s.renderTemplate("password_reset", data)
	if err != nil {
		return err
	}

	return s.Send(to, "Redefinição de Senha - PDF Brasil", body)
}

// SendPaymentConfirmed sends a payment confirmation email
func (s *Service) SendPaymentConfirmed(to, name string, amount float64, plan, paymentMethod string) error {
	data := PaymentConfirmedData{
		Name:          name,
		Amount:        fmt.Sprintf("R$ %.2f", amount),
		Plan:          plan,
		PaymentMethod: paymentMethod,
		DashboardURL:  "https://pdfbrasil.com.br/account",
	}

	body, err := s.renderTemplate("payment_confirmed", data)
	if err != nil {
		return err
	}

	return s.Send(to, "Pagamento Confirmado - PDF Brasil", body)
}

// SendSubscriptionCanceled sends a subscription cancellation email
func (s *Service) SendSubscriptionCanceled(to, name string, expiresAt string) error {
	data := SubscriptionCanceledData{
		Name:      name,
		ExpiresAt: expiresAt,
		BaseURL:   "https://pdfbrasil.com.br",
	}

	body, err := s.renderTemplate("subscription_canceled", data)
	if err != nil {
		return err
	}

	return s.Send(to, "Assinatura Cancelada - PDF Brasil", body)
}

// SendPaymentFailed sends a payment failure notification
func (s *Service) SendPaymentFailed(to, name string) error {
	data := PaymentFailedData{
		Name:       name,
		RetryURL:   "https://pdfbrasil.com.br/subscription",
		SupportURL: "mailto:suporte@pdfbrasil.com.br",
	}

	body, err := s.renderTemplate("payment_failed", data)
	if err != nil {
		return err
	}

	return s.Send(to, "Problema com seu Pagamento - PDF Brasil", body)
}

// renderTemplate renders an email template with data
func (s *Service) renderTemplate(name string, data interface{}) (string, error) {
	tmpl, ok := s.templates[name]
	if !ok {
		return "", fmt.Errorf("template %s not found", name)
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		return "", fmt.Errorf("failed to render template %s: %w", name, err)
	}

	return buf.String(), nil
}
