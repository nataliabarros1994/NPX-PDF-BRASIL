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

// RotateHandler handles PDF rotate operations
type RotateHandler struct {
	jobRepo  *postgres.JobRepository
	fileRepo *postgres.FileRepository
}

// NewRotateHandler creates a new rotate handler
func NewRotateHandler(jobRepo *postgres.JobRepository, fileRepo *postgres.FileRepository) *RotateHandler {
	return &RotateHandler{
		jobRepo:  jobRepo,
		fileRepo: fileRepo,
	}
}

// RotateRequest represents a rotate request
type RotateRequest struct {
	FileID string `json:"fileId" validate:"required"`
	Angle  int    `json:"angle" validate:"required,oneof=90 180 270"`
	Pages  string `json:"pages"` // "all" or specific pages like "1,3,5-7"
}

// Handle processes a rotate PDF request
func (h *RotateHandler) Handle(c *fiber.Ctx) error {
	var req RotateRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, "Invalid request body")
	}

	// Validate required fields
	if req.FileID == "" {
		return response.ValidationError(c, map[string]string{
			"fileId": "File ID is required",
		})
	}

	// Validate angle
	if req.Angle != 90 && req.Angle != 180 && req.Angle != 270 {
		return response.ValidationError(c, map[string]string{
			"angle": "Angle must be 90, 180, or 270 degrees",
		})
	}

	// Default to all pages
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

	// Create rotate options
	options := model.RotateOptions{
		Angle: req.Angle,
		Pages: req.Pages,
	}
	optionsJSON, _ := json.Marshal(options)

	// Create job
	job, err := h.jobRepo.Create(c.Context(), &model.JobCreate{
		UserID:     userID,
		Type:       model.JobTypeRotate,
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
		"angle":   req.Angle,
		"pages":   req.Pages,
	}

	_, err = queue.Enqueue(c.Context(), queue.TypePDFRotate, taskPayload, queueOpts)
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
