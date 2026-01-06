package tools

import (
	"encoding/json"
	"fmt"
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"github.com/pdfbrasil/api/internal/model"
	"github.com/pdfbrasil/api/internal/queue"
	"github.com/pdfbrasil/api/internal/repository/postgres"
	"github.com/pdfbrasil/api/pkg/response"
)

// PageNumbersHandler handles page numbering operations
type PageNumbersHandler struct {
	jobRepo  *postgres.JobRepository
	fileRepo *postgres.FileRepository
}

// NewPageNumbersHandler creates a new page numbers handler
func NewPageNumbersHandler(jobRepo *postgres.JobRepository, fileRepo *postgres.FileRepository) *PageNumbersHandler {
	return &PageNumbersHandler{
		jobRepo:  jobRepo,
		fileRepo: fileRepo,
	}
}

// PageNumbersRequest represents a page numbering request
type PageNumbersRequest struct {
	FileID     string `json:"fileId" validate:"required"`
	Position   string `json:"position"`   // "bottom-center", "bottom-left", "bottom-right", "top-center", "top-left", "top-right"
	Format     string `json:"format"`     // "1", "1/n", "Page 1", "Page 1 of n"
	StartPage  int    `json:"startPage"`  // Page to start numbering from (1-based)
	StartNumber int   `json:"startNumber"` // Starting number
	FontSize   int    `json:"fontSize"`   // Font size in points
	Margin     int    `json:"margin"`     // Margin from edge in points
}

// Handle processes a page numbering request
func (h *PageNumbersHandler) Handle(c *fiber.Ctx) error {
	var req PageNumbersRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, "Invalid request body")
	}

	if req.FileID == "" {
		return response.ValidationError(c, map[string]string{
			"fileId": "File ID is required",
		})
	}

	// Get user context (ID, premium status, limits)
	userCtx := GetUserContext(c)
	userID := userCtx.UserID
	limits := userCtx.Limits

	// Parse and validate file ID
	fileID, err := uuid.Parse(req.FileID)
	if err != nil {
		return response.BadRequest(c, "Invalid file ID")
	}

	// Get file and verify it's a PDF
	file, err := h.fileRepo.GetByID(c.Context(), fileID)
	if err != nil {
		return response.InternalError(c, "Failed to retrieve file")
	}
	if file == nil {
		return response.NotFound(c, "File not found")
	}

	// Security: Verify file ownership
	if file.UserID != nil {
		if userID == nil || *file.UserID != *userID {
			return response.Forbidden(c, "You do not have permission to use this file")
		}
	}

	// Validate file type
	if !file.IsPDF() {
		return response.BadRequest(c, "File must be a PDF")
	}

	if file.IsExpired() {
		return response.BadRequest(c, "File has expired")
	}

	// Check file size limit
	if file.SizeBytes > limits.FileSizeBytes {
		return response.Forbidden(c, fmt.Sprintf("File exceeds size limit of %d MB", limits.FileSizeBytes/(1024*1024)))
	}

	// Set defaults
	if req.Position == "" {
		req.Position = "bottom-center"
	}
	if req.Format == "" {
		req.Format = "1"
	}
	if req.StartPage == 0 {
		req.StartPage = 1
	}
	if req.StartNumber == 0 {
		req.StartNumber = 1
	}
	if req.FontSize == 0 {
		req.FontSize = 12
	}
	if req.Margin == 0 {
		req.Margin = 20
	}

	// Create job options
	options := map[string]interface{}{
		"position":    req.Position,
		"format":      req.Format,
		"startPage":   req.StartPage,
		"startNumber": req.StartNumber,
		"fontSize":    req.FontSize,
		"margin":      req.Margin,
	}
	optionsJSON, _ := json.Marshal(options)

	// Create job
	job, err := h.jobRepo.Create(c.Context(), &model.JobCreate{
		UserID:     userID,
		Type:       model.JobTypePageNumbers,
		InputFiles: []uuid.UUID{fileID},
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
		"job_id":       job.ID.String(),
		"file_id":      req.FileID,
		"position":     req.Position,
		"format":       req.Format,
		"start_page":   req.StartPage,
		"start_number": req.StartNumber,
		"font_size":    req.FontSize,
		"margin":       req.Margin,
	}

	_, err = queue.Enqueue(c.Context(), queue.TypePageNumbers, taskPayload, queueOpts)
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
