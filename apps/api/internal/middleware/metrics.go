package middleware

import (
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/adaptor"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var (
	// HTTP Metrics
	httpRequestsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "Total number of HTTP requests",
		},
		[]string{"method", "path", "status"},
	)

	httpRequestDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "http_request_duration_seconds",
			Help:    "HTTP request duration in seconds",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"method", "path", "status"},
	)

	httpRequestsInFlight = promauto.NewGauge(
		prometheus.GaugeOpts{
			Name: "http_requests_in_flight",
			Help: "Current number of HTTP requests being processed",
		},
	)

	// Authentication Metrics
	AuthAttemptsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "auth_attempts_total",
			Help: "Total number of authentication attempts",
		},
		[]string{"result", "method"},
	)

	AccountLockoutsTotal = promauto.NewCounter(
		prometheus.CounterOpts{
			Name: "account_lockouts_total",
			Help: "Total number of account lockouts",
		},
	)

	TokenBlacklistTotal = promauto.NewCounter(
		prometheus.CounterOpts{
			Name: "token_blacklist_total",
			Help: "Total number of tokens added to blacklist",
		},
	)

	AuthRevokedTokenAttempts = promauto.NewCounter(
		prometheus.CounterOpts{
			Name: "auth_revoked_token_attempts_total",
			Help: "Total attempts to use revoked tokens",
		},
	)

	// Rate Limiting Metrics
	RateLimitHitsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "rate_limit_hits_total",
			Help: "Total number of rate limit hits",
		},
		[]string{"endpoint"},
	)

	// File Upload Metrics
	FileUploadTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "file_upload_total",
			Help: "Total number of file uploads",
		},
		[]string{"status", "mime_type"},
	)

	FileUploadRejectedTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "file_upload_rejected_total",
			Help: "Total number of rejected file uploads",
		},
		[]string{"reason"},
	)

	FileUploadBytes = promauto.NewHistogram(
		prometheus.HistogramOpts{
			Name:    "file_upload_bytes",
			Help:    "Size of uploaded files in bytes",
			Buckets: []float64{1024, 10240, 102400, 1048576, 10485760, 104857600},
		},
	)

	// Job Processing Metrics
	JobProcessingDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "job_processing_duration_seconds",
			Help:    "Job processing duration in seconds",
			Buckets: []float64{0.1, 0.5, 1, 2, 5, 10, 30, 60, 120},
		},
		[]string{"job_type", "status"},
	)

	JobsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "jobs_total",
			Help: "Total number of jobs processed",
		},
		[]string{"job_type", "status"},
	)

	// Payment Metrics
	PaymentEventsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "payment_events_total",
			Help: "Total number of payment events",
		},
		[]string{"event", "status"},
	)

	SubscriptionEventsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "subscription_events_total",
			Help: "Total number of subscription events",
		},
		[]string{"event"},
	)

	ActiveSubscriptions = promauto.NewGauge(
		prometheus.GaugeOpts{
			Name: "active_subscriptions",
			Help: "Current number of active subscriptions",
		},
	)

	// Quota Metrics
	QuotaExceededTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "quota_exceeded_total",
			Help: "Total number of quota exceeded events",
		},
		[]string{"tier", "limit_type"},
	)

	// Database Metrics
	DBQueryDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "db_query_duration_seconds",
			Help:    "Database query duration in seconds",
			Buckets: []float64{0.001, 0.005, 0.01, 0.05, 0.1, 0.5, 1},
		},
		[]string{"operation"},
	)

	// External Service Metrics
	ExternalServiceRequests = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "external_service_requests_total",
			Help: "Total requests to external services",
		},
		[]string{"service"},
	)

	ExternalServiceErrors = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "external_service_errors_total",
			Help: "Total errors from external services",
		},
		[]string{"service"},
	)
)

// MetricsMiddleware collects HTTP metrics
func MetricsMiddleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		start := time.Now()

		// IMPORTANT: Capture path and method BEFORE c.Next()
		// Fiber reuses context buffers, so c.Path() after c.Next() may be corrupted
		path := string(c.Request().URI().Path()) // Make a copy of the path
		method := string(c.Request().Header.Method())

		httpRequestsInFlight.Inc()

		// Process request
		err := c.Next()

		// Record metrics with pre-captured values
		duration := time.Since(start).Seconds()
		status := strconv.Itoa(c.Response().StatusCode())
		normalizedPath := normalizePath(path)

		httpRequestsTotal.WithLabelValues(method, normalizedPath, status).Inc()
		httpRequestDuration.WithLabelValues(method, normalizedPath, status).Observe(duration)
		httpRequestsInFlight.Dec()

		return err
	}
}

// MetricsHandler returns the Prometheus metrics handler
func MetricsHandler() fiber.Handler {
	return adaptor.HTTPHandler(promhttp.Handler())
}

// normalizePath normalizes the path to avoid high cardinality
func normalizePath(path string) string {
	// Replace UUIDs with placeholder
	// This prevents metric explosion from unique paths

	// Keep exact paths that should not be normalized
	exactPaths := map[string]bool{
		"/api/v1/files/upload": true,
		"/api/v1/jobs/":        true, // trailing slash for job list
	}

	if exactPaths[path] {
		return path
	}

	// Common patterns to normalize (only if followed by UUID-like segment)
	patterns := map[string]string{
		"/api/v1/files/":     "/api/v1/files/:id",
		"/api/v1/jobs/":      "/api/v1/jobs/:id",
		"/api/v1/downloads/": "/api/v1/downloads/:id",
	}

	for prefix, replacement := range patterns {
		if len(path) > len(prefix) && path[:len(prefix)] == prefix {
			// Check if the remainder looks like a UUID (contains hyphen or is alphanumeric)
			remainder := path[len(prefix):]
			if isUUIDLike(remainder) {
				return replacement
			}
		}
	}

	return path
}

// isUUIDLike checks if a string looks like a UUID
func isUUIDLike(s string) bool {
	// UUID format: xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx
	if len(s) == 36 && s[8] == '-' && s[13] == '-' && s[18] == '-' && s[23] == '-' {
		return true
	}
	// Also check for shorter IDs (just alphanumeric, no slashes)
	for _, c := range s {
		if c == '/' {
			return false
		}
	}
	return len(s) > 8 // Assume IDs are at least 8 chars
}

// RecordAuthAttempt records an authentication attempt
func RecordAuthAttempt(success bool, method string) {
	result := "failed"
	if success {
		result = "success"
	}
	AuthAttemptsTotal.WithLabelValues(result, method).Inc()
}

// RecordAccountLockout records an account lockout
func RecordAccountLockout() {
	AccountLockoutsTotal.Inc()
}

// RecordTokenBlacklist records a token being blacklisted
func RecordTokenBlacklist() {
	TokenBlacklistTotal.Inc()
}

// RecordRevokedTokenAttempt records an attempt to use a revoked token
func RecordRevokedTokenAttempt() {
	AuthRevokedTokenAttempts.Inc()
}

// RecordRateLimitHit records a rate limit hit
func RecordRateLimitHit(endpoint string) {
	RateLimitHitsTotal.WithLabelValues(endpoint).Inc()
}

// RecordFileUpload records a file upload
func RecordFileUpload(success bool, mimeType string, sizeBytes int64) {
	status := "failed"
	if success {
		status = "success"
	}
	FileUploadTotal.WithLabelValues(status, mimeType).Inc()
	if success {
		FileUploadBytes.Observe(float64(sizeBytes))
	}
}

// RecordFileUploadRejected records a rejected file upload
func RecordFileUploadRejected(reason string) {
	FileUploadRejectedTotal.WithLabelValues(reason).Inc()
}

// RecordJob records a job
func RecordJob(jobType, status string, duration float64) {
	JobsTotal.WithLabelValues(jobType, status).Inc()
	JobProcessingDuration.WithLabelValues(jobType, status).Observe(duration)
}

// RecordPaymentEvent records a payment event
func RecordPaymentEvent(event, status string) {
	PaymentEventsTotal.WithLabelValues(event, status).Inc()
}

// RecordSubscriptionEvent records a subscription event
func RecordSubscriptionEvent(event string) {
	SubscriptionEventsTotal.WithLabelValues(event).Inc()
}

// RecordQuotaExceeded records a quota exceeded event
func RecordQuotaExceeded(tier, limitType string) {
	QuotaExceededTotal.WithLabelValues(tier, limitType).Inc()
}

// RecordDBQuery records a database query duration
func RecordDBQuery(operation string, duration float64) {
	DBQueryDuration.WithLabelValues(operation).Observe(duration)
}

// RecordExternalServiceRequest records an external service request
func RecordExternalServiceRequest(service string, success bool) {
	ExternalServiceRequests.WithLabelValues(service).Inc()
	if !success {
		ExternalServiceErrors.WithLabelValues(service).Inc()
	}
}
