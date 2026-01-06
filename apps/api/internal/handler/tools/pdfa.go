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

// PDFAHandler handles PDF/A conversion operations
type PDFAHandler struct {
	jobRepo  *postgres.JobRepository
	fileRepo *postgres.FileRepository
}

// NewPDFAHandler creates a new PDF/A handler
func NewPDFAHandler(jobRepo *postgres.JobRepository, fileRepo *postgres.FileRepository) *PDFAHandler {
	return &PDFAHandler{
		jobRepo:  jobRepo,
		fileRepo: fileRepo,
	}
}

// PDFARequest represents a PDF/A conversion request
type PDFARequest struct {
	FileID       string `json:"fileId" validate:"required"`
	ConformLevel string `json:"conformLevel"` // "1b", "2b", "3b" (default: "2b")
}

// Handle processes a PDF/A conversion request
func (h *PDFAHandler) Handle(c *fiber.Ctx) error {
	var req PDFARequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, "Invalid request body")
	}

	if req.FileID == "" {
		return response.ValidationError(c, map[string]string{
			"fileId": "File ID is required",
		})
	}

	// Set defaults
	if req.ConformLevel == "" {
		req.ConformLevel = "2b"
	}

	// Validate conform level
	validLevels := map[string]bool{"1b": true, "2b": true, "3b": true}
	if !validLevels[req.ConformLevel] {
		return response.ValidationError(c, map[string]string{
			"conformLevel": "Invalid conform level. Must be 1b, 2b, or 3b",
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

	// Get file from database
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

	// Validate file type (must be PDF)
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

	// Create job options
	options := map[string]interface{}{
		"conform_level": req.ConformLevel,
	}
	optionsJSON, _ := json.Marshal(options)

	// Create job
	job, err := h.jobRepo.Create(c.Context(), &model.JobCreate{
		UserID:     userID,
		Type:       model.JobTypePDFA,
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
		"job_id":        job.ID.String(),
		"file_id":       req.FileID,
		"conform_level": req.ConformLevel,
	}

	_, err = queue.Enqueue(c.Context(), queue.TypePDFA, taskPayload, queueOpts)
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
