package tools

import (
	"encoding/json"
	"log"
	"net/url"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"github.com/pdfbrasil/api/internal/model"
	"github.com/pdfbrasil/api/internal/queue"
	"github.com/pdfbrasil/api/internal/repository/postgres"
	"github.com/pdfbrasil/api/pkg/response"
)

// HTMLToPDFHandler handles HTML to PDF conversion operations
type HTMLToPDFHandler struct {
	jobRepo  *postgres.JobRepository
	fileRepo *postgres.FileRepository
}

// NewHTMLToPDFHandler creates a new HTML to PDF handler
func NewHTMLToPDFHandler(jobRepo *postgres.JobRepository, fileRepo *postgres.FileRepository) *HTMLToPDFHandler {
	return &HTMLToPDFHandler{
		jobRepo:  jobRepo,
		fileRepo: fileRepo,
	}
}

// HTMLToPDFRequest represents an HTML to PDF conversion request
type HTMLToPDFRequest struct {
	URL          string  `json:"url"`             // URL to convert (mutually exclusive with html)
	HTML         string  `json:"html"`            // Raw HTML to convert
	PageSize     string  `json:"pageSize"`        // "a4", "letter", "legal" (default: "a4")
	Orientation  string  `json:"orientation"`     // "portrait", "landscape" (default: "portrait")
	MarginTop    int     `json:"marginTop"`       // Top margin in mm (default: 10)
	MarginBottom int     `json:"marginBottom"`    // Bottom margin in mm (default: 10)
	MarginLeft   int     `json:"marginLeft"`      // Left margin in mm (default: 10)
	MarginRight  int     `json:"marginRight"`     // Right margin in mm (default: 10)
	PrintBg      bool    `json:"printBackground"` // Print background graphics (default: true)
	Scale        float64 `json:"scale"`           // Scale factor (0.1-2.0, default: 1.0)
}

// Handle processes an HTML to PDF conversion request
func (h *HTMLToPDFHandler) Handle(c *fiber.Ctx) error {
	var req HTMLToPDFRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, "Invalid request body")
	}

	// Validate that either URL or HTML is provided, but not both
	if req.URL == "" && req.HTML == "" {
		return response.ValidationError(c, map[string]string{
			"url": "Either URL or HTML content is required",
		})
	}

	if req.URL != "" && req.HTML != "" {
		return response.ValidationError(c, map[string]string{
			"url": "Provide either URL or HTML, not both",
		})
	}

	// Validate URL if provided
	if req.URL != "" {
		parsedURL, err := url.Parse(req.URL)
		if err != nil || (parsedURL.Scheme != "http" && parsedURL.Scheme != "https") {
			return response.ValidationError(c, map[string]string{
				"url": "Invalid URL. Must be a valid HTTP or HTTPS URL",
			})
		}

		// Security: Block internal/private IPs
		host := strings.ToLower(parsedURL.Hostname())
		blockedHosts := []string{"localhost", "127.0.0.1", "0.0.0.0", "::1"}
		for _, blocked := range blockedHosts {
			if host == blocked || strings.HasPrefix(host, "192.168.") || strings.HasPrefix(host, "10.") || strings.HasPrefix(host, "172.") {
				return response.ValidationError(c, map[string]string{
					"url": "Internal/private URLs are not allowed",
				})
			}
		}
	}

	// Validate HTML length if provided
	if req.HTML != "" && len(req.HTML) > 5*1024*1024 { // 5MB limit
		return response.ValidationError(c, map[string]string{
			"html": "HTML content exceeds maximum size of 5MB",
		})
	}

	// Set defaults
	if req.PageSize == "" {
		req.PageSize = "a4"
	}
	if req.Orientation == "" {
		req.Orientation = "portrait"
	}
	if req.MarginTop == 0 {
		req.MarginTop = 10
	}
	if req.MarginBottom == 0 {
		req.MarginBottom = 10
	}
	if req.MarginLeft == 0 {
		req.MarginLeft = 10
	}
	if req.MarginRight == 0 {
		req.MarginRight = 10
	}
	if req.Scale == 0 {
		req.Scale = 1.0
	}

	// Validate page size
	validSizes := map[string]bool{"a4": true, "letter": true, "legal": true, "a3": true, "a5": true}
	if !validSizes[strings.ToLower(req.PageSize)] {
		return response.ValidationError(c, map[string]string{
			"pageSize": "Invalid page size. Must be a4, letter, legal, a3, or a5",
		})
	}

	// Validate orientation
	if req.Orientation != "portrait" && req.Orientation != "landscape" {
		return response.ValidationError(c, map[string]string{
			"orientation": "Invalid orientation. Must be portrait or landscape",
		})
	}

	// Validate scale
	if req.Scale < 0.1 || req.Scale > 2.0 {
		return response.ValidationError(c, map[string]string{
			"scale": "Scale must be between 0.1 and 2.0",
		})
	}

	// Get user context (ID, premium status, limits)
	userCtx := GetUserContext(c)
	userID := userCtx.UserID
	limits := userCtx.Limits

	// Create job options
	options := map[string]interface{}{
		"url":              req.URL,
		"html":             req.HTML,
		"page_size":        req.PageSize,
		"orientation":      req.Orientation,
		"margin_top":       req.MarginTop,
		"margin_bottom":    req.MarginBottom,
		"margin_left":      req.MarginLeft,
		"margin_right":     req.MarginRight,
		"print_background": req.PrintBg,
		"scale":            req.Scale,
	}
	optionsJSON, _ := json.Marshal(options)

	// Create job (no input files for HTML to PDF)
	job, err := h.jobRepo.Create(c.Context(), &model.JobCreate{
		UserID:     userID,
		Type:       model.JobTypeHTMLToPDF,
		InputFiles: []uuid.UUID{}, // No input files
		Options:    optionsJSON,
	})
	if err != nil {
		return response.InternalError(c, "Failed to create job")
	}

	// Enqueue task
	queueOpts := queue.DefaultOptions()
	if userID != nil && limits.QueuePriority == 3 {
		queueOpts = queue.PremiumOptions()
	}

	taskPayload := map[string]interface{}{
		"job_id":           job.ID.String(),
		"url":              req.URL,
		"html":             req.HTML,
		"page_size":        req.PageSize,
		"orientation":      req.Orientation,
		"margin_top":       req.MarginTop,
		"margin_bottom":    req.MarginBottom,
		"margin_left":      req.MarginLeft,
		"margin_right":     req.MarginRight,
		"print_background": req.PrintBg,
		"scale":            req.Scale,
	}

	_, err = queue.Enqueue(c.Context(), queue.TypeHTMLToPDF, taskPayload, queueOpts)
	if err != nil {
		if markErr := h.jobRepo.MarkFailed(c.Context(), job.ID, "Failed to enqueue task"); markErr != nil {
			log.Printf("Failed to mark job as failed: %v", markErr)
		}
		return response.InternalError(c, "Failed to queue processing task")
	}

	return response.Created(c, map[string]interface{}{
		"jobId":   job.ID.String(),
		"status":  job.Status,
		"pollUrl": "/api/v1/jobs/" + job.ID.String(),
	})
}
