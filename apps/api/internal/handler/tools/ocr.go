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

// OCRHandler handles PDF OCR operations
type OCRHandler struct {
	jobRepo  *postgres.JobRepository
	fileRepo *postgres.FileRepository
}

// NewOCRHandler creates a new OCR handler
func NewOCRHandler(jobRepo *postgres.JobRepository, fileRepo *postgres.FileRepository) *OCRHandler {
	return &OCRHandler{
		jobRepo:  jobRepo,
		fileRepo: fileRepo,
	}
}

// OCRRequest represents an OCR request
type OCRRequest struct {
	FileID   string `json:"fileId" validate:"required"`
	Language string `json:"language"` // "por", "eng", "spa", etc. Default: "por"
	Pages    string `json:"pages"`    // "all" or specific pages like "1,3,5-7"
	Deskew   bool   `json:"deskew"`   // Auto-straighten scanned pages
	Enhance  bool   `json:"enhance"`  // Enhance image quality before OCR
}

// Handle processes an OCR request
func (h *OCRHandler) Handle(c *fiber.Ctx) error {
	var req OCRRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, "Invalid request body")
	}

	if req.FileID == "" {
		return response.ValidationError(c, map[string]string{
			"fileId": "File ID is required",
		})
	}

	// Set defaults
	if req.Language == "" {
		req.Language = "por" // Portuguese default for Brazil
	}
	if req.Pages == "" {
		req.Pages = "all"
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
		"language": req.Language,
		"pages":    req.Pages,
		"deskew":   req.Deskew,
		"enhance":  req.Enhance,
	}
	optionsJSON, _ := json.Marshal(options)

	// Create job
	job, err := h.jobRepo.Create(c.Context(), &model.JobCreate{
		UserID:     userID,
		Type:       model.JobTypeOCR,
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
		"job_id":   job.ID.String(),
		"file_id":  req.FileID,
		"language": req.Language,
		"pages":    req.Pages,
		"deskew":   req.Deskew,
		"enhance":  req.Enhance,
	}

	_, err = queue.Enqueue(c.Context(), queue.TypeOCR, taskPayload, queueOpts)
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
