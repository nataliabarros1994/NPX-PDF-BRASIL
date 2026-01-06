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

// CompressHandler handles PDF compress operations
type CompressHandler struct {
	jobRepo  *postgres.JobRepository
	fileRepo *postgres.FileRepository
}

// NewCompressHandler creates a new compress handler
func NewCompressHandler(jobRepo *postgres.JobRepository, fileRepo *postgres.FileRepository) *CompressHandler {
	return &CompressHandler{
		jobRepo:  jobRepo,
		fileRepo: fileRepo,
	}
}

// CompressRequest represents a compress request
type CompressRequest struct {
	FileID string `json:"fileId" validate:"required"`
	Level  string `json:"level" validate:"oneof=low medium high"`
}

// Handle processes a compress PDF request
func (h *CompressHandler) Handle(c *fiber.Ctx) error {
	var req CompressRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, "Invalid request body")
	}

	// Validate required fields
	if req.FileID == "" {
		return response.ValidationError(c, map[string]string{
			"fileId": "File ID is required",
		})
	}

	// Default compression level
	if req.Level == "" {
		req.Level = "medium"
	}

	// Validate level
	if req.Level != "low" && req.Level != "medium" && req.Level != "high" {
		return response.ValidationError(c, map[string]string{
			"level": "Level must be 'low', 'medium', or 'high'",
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

	// Create compress options
	options := model.CompressOptions{
		Level: req.Level,
	}
	optionsJSON, _ := json.Marshal(options)

	// Create job
	job, err := h.jobRepo.Create(c.Context(), &model.JobCreate{
		UserID:     userID,
		Type:       model.JobTypeCompress,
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
		"level":   req.Level,
	}

	_, err = queue.Enqueue(c.Context(), queue.TypePDFCompress, taskPayload, queueOpts)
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
