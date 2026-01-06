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

// MergeHandler handles PDF merge operations
type MergeHandler struct {
	jobRepo  *postgres.JobRepository
	fileRepo *postgres.FileRepository
}

// NewMergeHandler creates a new merge handler
func NewMergeHandler(jobRepo *postgres.JobRepository, fileRepo *postgres.FileRepository) *MergeHandler {
	return &MergeHandler{
		jobRepo:  jobRepo,
		fileRepo: fileRepo,
	}
}

// MergeRequest represents a merge request
type MergeRequest struct {
	FileIDs []string `json:"fileIds" validate:"required,min=2,max=50"`
	Order   []int    `json:"order,omitempty"`
}

// Handle processes a merge PDF request
func (h *MergeHandler) Handle(c *fiber.Ctx) error {
	var req MergeRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, "Invalid request body")
	}

	// Validate minimum files
	if len(req.FileIDs) < 2 {
		return response.ValidationError(c, map[string]string{
			"fileIds": "At least 2 files are required to merge",
		})
	}

	// Get user context (ID, premium status, limits)
	userCtx := GetUserContext(c)
	userID := userCtx.UserID
	limits := userCtx.Limits

	// Check file count limit
	if len(req.FileIDs) > limits.FilesPerOperation {
		return response.Forbidden(c, fmt.Sprintf("Free users can merge up to %d files. Upgrade to Premium for more.", limits.FilesPerOperation))
	}

	// Parse and validate file IDs
	fileIDs := make([]uuid.UUID, len(req.FileIDs))
	for i, idStr := range req.FileIDs {
		id, err := uuid.Parse(idStr)
		if err != nil {
			return response.BadRequest(c, "Invalid file ID: "+idStr)
		}
		fileIDs[i] = id
	}

	// Verify all files exist and are PDFs
	files, err := h.fileRepo.GetByIDs(c.Context(), fileIDs)
	if err != nil {
		return response.InternalError(c, "Failed to validate files")
	}
	if len(files) != len(fileIDs) {
		return response.NotFound(c, "One or more files not found or expired")
	}

	// Check all files are PDFs, verify ownership, and calculate total size
	var totalSize int64
	for _, f := range files {
		// Security: Verify file ownership
		// Files belonging to a user can only be used by that user
		// Anonymous files (no owner) can be used by anyone
		if f.UserID != nil {
			if userID == nil || *f.UserID != *userID {
				return response.Forbidden(c, "You do not have permission to use one or more files")
			}
		}

		if !f.IsPDF() {
			return response.BadRequest(c, "All files must be PDFs. Found: "+f.MimeType)
		}
		if f.IsExpired() {
			return response.BadRequest(c, "File has expired: "+f.OriginalName)
		}
		totalSize += f.SizeBytes
	}

	// Check total size limit
	if totalSize > limits.TotalSizeBytes {
		maxSizeMB := limits.TotalSizeBytes / (1024 * 1024)
		return response.Forbidden(c, fmt.Sprintf("Total file size exceeds limit. Maximum allowed: %dMB. Upgrade to Premium for higher limits.", maxSizeMB))
	}

	// Create merge options
	options := model.MergeOptions{Order: req.Order}
	optionsJSON, _ := json.Marshal(options)

	// Create job
	job, err := h.jobRepo.Create(c.Context(), &model.JobCreate{
		UserID:     userID,
		Type:       model.JobTypeMerge,
		InputFiles: fileIDs,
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
		"file_ids": req.FileIDs,
		"order":    req.Order,
	}

	_, err = queue.Enqueue(c.Context(), queue.TypePDFMerge, taskPayload, queueOpts)
	if err != nil {
		// Mark job as failed if we can't enqueue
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
