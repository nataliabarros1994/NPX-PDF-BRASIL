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

// ImageToPDFHandler handles image to PDF conversion operations
type ImageToPDFHandler struct {
	jobRepo  *postgres.JobRepository
	fileRepo *postgres.FileRepository
}

// NewImageToPDFHandler creates a new image to PDF handler
func NewImageToPDFHandler(jobRepo *postgres.JobRepository, fileRepo *postgres.FileRepository) *ImageToPDFHandler {
	return &ImageToPDFHandler{
		jobRepo:  jobRepo,
		fileRepo: fileRepo,
	}
}

// ImageToPDFRequest represents an image to PDF conversion request
type ImageToPDFRequest struct {
	FileIDs  []string `json:"fileIds" validate:"required,min=1,max=50"`
	PageSize string   `json:"pageSize" validate:"oneof=a4 letter original"`
}

// Handle processes an image to PDF conversion request
func (h *ImageToPDFHandler) Handle(c *fiber.Ctx) error {
	var req ImageToPDFRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, "Invalid request body")
	}

	// Validate required fields
	if len(req.FileIDs) == 0 {
		return response.ValidationError(c, map[string]string{
			"fileIds": "At least one image file is required",
		})
	}

	// Default page size
	if req.PageSize == "" {
		req.PageSize = "a4"
	}

	// Validate page size
	if req.PageSize != "a4" && req.PageSize != "letter" && req.PageSize != "original" {
		return response.ValidationError(c, map[string]string{
			"pageSize": "Page size must be 'a4', 'letter', or 'original'",
		})
	}

	// Get user context (ID, premium status, limits)
	userCtx := GetUserContext(c)
	userID := userCtx.UserID
	limits := userCtx.Limits

	// Check file count limit
	if len(req.FileIDs) > limits.FilesPerOperation {
		return response.Forbidden(c, "Free users can convert up to 3 images. Upgrade to Premium for more.")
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

	// Verify all files exist and are images
	files, err := h.fileRepo.GetByIDs(c.Context(), fileIDs)
	if err != nil {
		return response.InternalError(c, "Failed to validate files")
	}
	if len(files) != len(fileIDs) {
		return response.NotFound(c, "One or more files not found or expired")
	}

	// Check all files are images, verify ownership, and calculate total size
	var totalSize int64
	for _, f := range files {
		// Security: Verify file ownership
		if f.UserID != nil {
			if userID == nil || *f.UserID != *userID {
				return response.Forbidden(c, "You do not have permission to use one or more files")
			}
		}

		if !f.IsImage() {
			return response.BadRequest(c, "All files must be images (JPG, PNG). Found: "+f.MimeType)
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

	// Create conversion options
	options := model.ImageToPDFOptions{
		PageSize: req.PageSize,
	}
	optionsJSON, _ := json.Marshal(options)

	// Create job
	job, err := h.jobRepo.Create(c.Context(), &model.JobCreate{
		UserID:     userID,
		Type:       model.JobTypeImageToPDF,
		InputFiles: fileIDs,
		Options:    optionsJSON,
	})
	if err != nil {
		return response.InternalError(c, "Failed to create job")
	}

	// Determine queue priority
	queueOpts := queue.DefaultOptions()
	if userID != nil && limits.QueuePriority == 3 {
		queueOpts = queue.PremiumOptions()
	}

	// Enqueue task
	taskPayload := map[string]interface{}{
		"job_id":    job.ID.String(),
		"file_ids":  req.FileIDs,
		"page_size": req.PageSize,
	}

	_, err = queue.Enqueue(c.Context(), queue.TypeImageToPDF, taskPayload, queueOpts)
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
