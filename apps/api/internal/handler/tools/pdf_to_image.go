package tools

import (
    "log"
	"encoding/json"
	"fmt"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"github.com/pdfbrasil/api/internal/model"
	"github.com/pdfbrasil/api/internal/queue"
	"github.com/pdfbrasil/api/internal/repository/postgres"
	"github.com/pdfbrasil/api/pkg/response"
)

// PDFToImageHandler handles PDF to image conversion operations
type PDFToImageHandler struct {
	jobRepo  *postgres.JobRepository
	fileRepo *postgres.FileRepository
}

// NewPDFToImageHandler creates a new PDF to image handler
func NewPDFToImageHandler(jobRepo *postgres.JobRepository, fileRepo *postgres.FileRepository) *PDFToImageHandler {
	return &PDFToImageHandler{
		jobRepo:  jobRepo,
		fileRepo: fileRepo,
	}
}

// PDFToImageRequest represents a PDF to image conversion request
type PDFToImageRequest struct {
	FileID string `json:"fileId" validate:"required"`
	Format string `json:"format" validate:"oneof=jpg png"`
	DPI    int    `json:"dpi" validate:"oneof=72 150 300"`
}

// Handle processes a PDF to image conversion request
func (h *PDFToImageHandler) Handle(c *fiber.Ctx) error {
	var req PDFToImageRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, "Invalid request body")
	}

	// Validate required fields
	if req.FileID == "" {
		return response.ValidationError(c, map[string]string{
			"fileId": "File ID is required",
		})
	}

	// Default format
	if req.Format == "" {
		req.Format = "jpg"
	}

	// Validate format
	if req.Format != "jpg" && req.Format != "png" {
		return response.ValidationError(c, map[string]string{
			"format": "Format must be 'jpg' or 'png'",
		})
	}

	// Default DPI
	if req.DPI == 0 {
		req.DPI = 150
	}

	// Validate DPI
	if req.DPI != 72 && req.DPI != 150 && req.DPI != 300 {
		return response.ValidationError(c, map[string]string{
			"dpi": "DPI must be 72, 150, or 300",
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

	// Verify file exists and is a PDF
	file, err := h.fileRepo.GetByID(c.Context(), fileID)
	if err != nil {
		return response.InternalError(c, "Failed to validate file")
	}
	if file == nil {
		return response.NotFound(c, "File not found or expired")
	}

	// Security: Verify file ownership
	if file.UserID != nil {
		if userID == nil || *file.UserID != *userID {
			return response.Forbidden(c, "You do not have permission to use this file")
		}
	}

	if !file.IsPDF() {
		return response.BadRequest(c, "File must be a PDF")
	}
	if file.IsExpired() {
		return response.BadRequest(c, "File has expired")
	}

	// Check file size limit
	if file.SizeBytes > limits.FileSizeBytes {
		maxSizeMB := limits.FileSizeBytes / (1024 * 1024)
		return response.Forbidden(c, fmt.Sprintf("File size exceeds limit. Maximum allowed: %dMB. Upgrade to Premium for higher limits.", maxSizeMB))
	}

	// Create conversion options
	options := model.PDFToImageOptions{
		Format: req.Format,
		DPI:    req.DPI,
	}
	optionsJSON, _ := json.Marshal(options)

	// Create job
	job, err := h.jobRepo.Create(c.Context(), &model.JobCreate{
		UserID:     userID,
		Type:       model.JobTypePDFToImage,
		InputFiles: []uuid.UUID{fileID},
		Options:    optionsJSON,
	})
	if err != nil {
		return response.InternalError(c, "Failed to create job")
	}

	// Determine queue priority based on premium status
	queueOpts := queue.DefaultOptions()
	if userCtx.IsPremium {
		queueOpts = queue.PremiumOptions()
	}

	// Enqueue task
	taskPayload := map[string]interface{}{
		"job_id":  job.ID.String(),
		"file_id": req.FileID,
		"format":  req.Format,
		"dpi":     req.DPI,
	}

	_, err = queue.Enqueue(c.Context(), queue.TypePDFToImage, taskPayload, queueOpts)
	if err != nil {
		if markErr := h.jobRepo.MarkFailed(c.Context(), job.ID, "Failed to enqueue task"); markErr != nil { log.Printf("Failed to mark job as failed: %v", markErr) }
		return response.InternalError(c, "Failed to queue processing task")
	}

	return response.Created(c, map[string]interface{}{
		"jobId":   job.ID.String(),
		"status":  job.Status,
		"pollUrl": "/api/v1/jobs/" + job.ID.String(),
	})
}
