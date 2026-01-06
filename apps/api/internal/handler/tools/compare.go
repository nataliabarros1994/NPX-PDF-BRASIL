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

// CompareHandler handles PDF comparison operations
type CompareHandler struct {
	jobRepo  *postgres.JobRepository
	fileRepo *postgres.FileRepository
}

// NewCompareHandler creates a new compare handler
func NewCompareHandler(jobRepo *postgres.JobRepository, fileRepo *postgres.FileRepository) *CompareHandler {
	return &CompareHandler{
		jobRepo:  jobRepo,
		fileRepo: fileRepo,
	}
}

// CompareRequest represents a compare request
type CompareRequest struct {
	FileID1    string `json:"fileId1" validate:"required"`
	FileID2    string `json:"fileId2" validate:"required"`
	OutputMode string `json:"outputMode"` // "sideBySide", "overlay", "diff" (default: "sideBySide")
}

// Handle processes a compare request
func (h *CompareHandler) Handle(c *fiber.Ctx) error {
	var req CompareRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, "Invalid request body")
	}

	if req.FileID1 == "" {
		return response.ValidationError(c, map[string]string{
			"fileId1": "First file ID is required",
		})
	}

	if req.FileID2 == "" {
		return response.ValidationError(c, map[string]string{
			"fileId2": "Second file ID is required",
		})
	}

	// Set defaults
	if req.OutputMode == "" {
		req.OutputMode = "sideBySide"
	}

	// Validate output mode
	validModes := map[string]bool{"sideBySide": true, "overlay": true, "diff": true}
	if !validModes[req.OutputMode] {
		return response.ValidationError(c, map[string]string{
			"outputMode": "Invalid output mode. Must be sideBySide, overlay, or diff",
		})
	}

	// Get user context (ID, premium status, limits)
	userCtx := GetUserContext(c)
	userID := userCtx.UserID
	limits := userCtx.Limits

	// Parse and validate file IDs
	fileID1, err := uuid.Parse(req.FileID1)
	if err != nil {
		return response.ValidationError(c, map[string]string{
			"fileId1": "Invalid file ID format",
		})
	}

	fileID2, err := uuid.Parse(req.FileID2)
	if err != nil {
		return response.ValidationError(c, map[string]string{
			"fileId2": "Invalid file ID format",
		})
	}

	// Get files from database
	file1, err := h.fileRepo.GetByID(c.Context(), fileID1)
	if err != nil || file1 == nil {
		return response.NotFound(c, "First file not found")
	}

	file2, err := h.fileRepo.GetByID(c.Context(), fileID2)
	if err != nil || file2 == nil {
		return response.NotFound(c, "Second file not found")
	}

	// Security: Verify file ownership
	if file1.UserID != nil {
		if userID == nil || *file1.UserID != *userID {
			return response.Forbidden(c, "You do not have permission to use the first file")
		}
	}
	if file2.UserID != nil {
		if userID == nil || *file2.UserID != *userID {
			return response.Forbidden(c, "You do not have permission to use the second file")
		}
	}

	// Validate file types (must be PDFs)
	if !file1.IsPDF() {
		return response.ValidationError(c, map[string]string{
			"fileId1": "First file must be a PDF",
		})
	}

	if !file2.IsPDF() {
		return response.ValidationError(c, map[string]string{
			"fileId2": "Second file must be a PDF",
		})
	}

	// Check file size limits
	if file1.SizeBytes > limits.FileSizeBytes {
		return response.Forbidden(c, fmt.Sprintf("First file exceeds size limit of %d MB", limits.FileSizeBytes/(1024*1024)))
	}
	if file2.SizeBytes > limits.FileSizeBytes {
		return response.Forbidden(c, fmt.Sprintf("Second file exceeds size limit of %d MB", limits.FileSizeBytes/(1024*1024)))
	}

	// Create job options
	options := map[string]interface{}{
		"output_mode": req.OutputMode,
	}
	optionsJSON, _ := json.Marshal(options)

	// Create job
	job, err := h.jobRepo.Create(c.Context(), &model.JobCreate{
		UserID:     userID,
		Type:       model.JobTypeCompare,
		InputFiles: []uuid.UUID{fileID1, fileID2},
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
		"job_id":      job.ID.String(),
		"file_id_1":   req.FileID1,
		"file_id_2":   req.FileID2,
		"output_mode": req.OutputMode,
	}

	_, err = queue.Enqueue(c.Context(), queue.TypeCompare, taskPayload, queueOpts)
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
