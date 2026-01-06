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

// RepairHandler handles PDF repair operations
type RepairHandler struct {
	jobRepo  *postgres.JobRepository
	fileRepo *postgres.FileRepository
}

// NewRepairHandler creates a new repair handler
func NewRepairHandler(jobRepo *postgres.JobRepository, fileRepo *postgres.FileRepository) *RepairHandler {
	return &RepairHandler{
		jobRepo:  jobRepo,
		fileRepo: fileRepo,
	}
}

// RepairRequest represents a repair request
type RepairRequest struct {
	FileID string `json:"fileId" validate:"required"`
}

// Handle processes a repair request
func (h *RepairHandler) Handle(c *fiber.Ctx) error {
	var req RepairRequest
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

	// Create job options (empty for repair)
	options := map[string]interface{}{}
	optionsJSON, _ := json.Marshal(options)

	// Create job
	job, err := h.jobRepo.Create(c.Context(), &model.JobCreate{
		UserID:     userID,
		Type:       model.JobTypeRepair,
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
		"job_id":  job.ID.String(),
		"file_id": req.FileID,
	}

	_, err = queue.Enqueue(c.Context(), queue.TypeRepair, taskPayload, queueOpts)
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
