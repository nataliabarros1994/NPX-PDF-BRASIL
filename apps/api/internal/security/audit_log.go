package security

import (
	"context"
	"encoding/json"
	"log"
	"os"
	"sync"
	"time"
)

// AuditEventType defines types of auditable events
type AuditEventType string

const (
	// Authentication events
	AuditLoginSuccess    AuditEventType = "LOGIN_SUCCESS"
	AuditLoginFailed     AuditEventType = "LOGIN_FAILED"
	AuditLogout          AuditEventType = "LOGOUT"
	AuditAccountLocked   AuditEventType = "ACCOUNT_LOCKED"
	AuditPasswordChanged AuditEventType = "PASSWORD_CHANGED"
	AuditAccountCreated  AuditEventType = "ACCOUNT_CREATED"

	// Authorization events
	AuditAccessDenied          AuditEventType = "ACCESS_DENIED"
	AuditPrivilegeEscalation   AuditEventType = "PRIVILEGE_ESCALATION_ATTEMPT"

	// File events
	AuditFileUploaded  AuditEventType = "FILE_UPLOADED"
	AuditFileDeleted   AuditEventType = "FILE_DELETED"
	AuditFileProcessed AuditEventType = "FILE_PROCESSED"

	// Payment events
	AuditPaymentCreated       AuditEventType = "PAYMENT_CREATED"
	AuditPaymentFailed        AuditEventType = "PAYMENT_FAILED"
	AuditSubscriptionCreated  AuditEventType = "SUBSCRIPTION_CREATED"
	AuditSubscriptionCanceled AuditEventType = "SUBSCRIPTION_CANCELED"

	// Security events
	AuditSuspiciousActivity AuditEventType = "SUSPICIOUS_ACTIVITY"
	AuditRateLimitExceeded  AuditEventType = "RATE_LIMIT_EXCEEDED"
	AuditInvalidToken       AuditEventType = "INVALID_TOKEN"
)

// AuditEvent represents a logged security event
type AuditEvent struct {
	Timestamp time.Time              `json:"timestamp"`
	EventType AuditEventType         `json:"event_type"`
	UserID    string                 `json:"user_id,omitempty"`
	Email     string                 `json:"email,omitempty"`
	IPAddress string                 `json:"ip_address"`
	UserAgent string                 `json:"user_agent,omitempty"`
	Resource  string                 `json:"resource,omitempty"`
	Action    string                 `json:"action,omitempty"`
	Success   bool                   `json:"success"`
	Details   map[string]interface{} `json:"details,omitempty"`
	RequestID string                 `json:"request_id,omitempty"`
}

// AuditLogger handles security event logging
type AuditLogger struct {
	mu       sync.Mutex
	logger   *log.Logger
	filePath string
	file     *os.File
	isDev    bool
}

// NewAuditLogger creates a new audit logger
func NewAuditLogger(env string) *AuditLogger {
	al := &AuditLogger{
		isDev: env != "production",
	}

	if al.isDev {
		al.logger = log.New(os.Stdout, "[AUDIT] ", log.LstdFlags)
	} else {
		// Production: log to file
		logDir := "/var/log/pdfbrasil"
		if err := os.MkdirAll(logDir, 0750); err != nil { // #nosec G301 - secure permissions for log dir
			// Fallback to stdout
			al.logger = log.New(os.Stdout, "[AUDIT] ", log.LstdFlags)
			return al
		}

		filePath := logDir + "/audit.log"
		file, err := os.OpenFile(filePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0600)
		if err != nil {
			al.logger = log.New(os.Stdout, "[AUDIT] ", log.LstdFlags)
			return al
		}

		al.file = file
		al.filePath = filePath
		al.logger = log.New(file, "", 0)
	}

	return al
}

// Log logs an audit event
func (al *AuditLogger) Log(ctx context.Context, event AuditEvent) {
	event.Timestamp = time.Now().UTC()

	al.mu.Lock()
	defer al.mu.Unlock()

	data, err := json.Marshal(event)
	if err != nil {
		return
	}

	al.logger.Println(string(data))
}

// LogLogin logs authentication attempts
func (al *AuditLogger) LogLogin(ctx context.Context, email, ipAddress, userAgent string, success bool, userID string) {
	al.Log(ctx, AuditEvent{
		EventType: func() AuditEventType {
			if success {
				return AuditLoginSuccess
			}
			return AuditLoginFailed
		}(),
		UserID:    userID,
		Email:     email,
		IPAddress: ipAddress,
		UserAgent: userAgent,
		Success:   success,
	})
}

// LogAccountLocked logs account lockout events
func (al *AuditLogger) LogAccountLocked(ctx context.Context, email, ipAddress, reason string) {
	al.Log(ctx, AuditEvent{
		EventType: AuditAccountLocked,
		Email:     email,
		IPAddress: ipAddress,
		Success:   false,
		Details:   map[string]interface{}{"reason": reason},
	})
}

// LogAccessDenied logs unauthorized access attempts
func (al *AuditLogger) LogAccessDenied(ctx context.Context, userID, resource, action, ipAddress string) {
	al.Log(ctx, AuditEvent{
		EventType: AuditAccessDenied,
		UserID:    userID,
		IPAddress: ipAddress,
		Resource:  resource,
		Action:    action,
		Success:   false,
	})
}

// LogFileEvent logs file-related events
func (al *AuditLogger) LogFileEvent(ctx context.Context, eventType AuditEventType, userID, fileID, ipAddress string, details map[string]interface{}) {
	al.Log(ctx, AuditEvent{
		EventType: eventType,
		UserID:    userID,
		IPAddress: ipAddress,
		Resource:  fileID,
		Success:   true,
		Details:   details,
	})
}

// LogPaymentEvent logs payment-related events
func (al *AuditLogger) LogPaymentEvent(ctx context.Context, eventType AuditEventType, userID string, success bool, details map[string]interface{}) {
	al.Log(ctx, AuditEvent{
		EventType: eventType,
		UserID:    userID,
		Success:   success,
		Details:   details,
	})
}

// LogSuspiciousActivity logs potential security threats
func (al *AuditLogger) LogSuspiciousActivity(ctx context.Context, userID, ipAddress, description string, details map[string]interface{}) {
	if details == nil {
		details = make(map[string]interface{})
	}
	details["description"] = description

	al.Log(ctx, AuditEvent{
		EventType: AuditSuspiciousActivity,
		UserID:    userID,
		IPAddress: ipAddress,
		Success:   false,
		Details:   details,
	})
}

// Close closes the audit log file
func (al *AuditLogger) Close() error {
	if al.file != nil {
		return al.file.Close()
	}
	return nil
}
