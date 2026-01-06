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

// SplitHandler handles PDF split operations
type SplitHandler struct {
	jobRepo  *postgres.JobRepository
	fileRepo *postgres.FileRepository
}

// NewSplitHandler creates a new split handler
func NewSplitHandler(jobRepo *postgres.JobRepository, fileRepo *postgres.FileRepository) *SplitHandler {
	return &SplitHandler{
		jobRepo:  jobRepo,
		fileRepo: fileRepo,
	}
}

// SplitRequest represents a split request
type SplitRequest struct {
	FileID string `json:"fileId" validate:"required"`
	Mode   string `json:"mode" validate:"required,oneof=pages ranges every"`
	Pages  string `json:"pages"` // e.g., "1-3,5,7-10" or "2" for every N pages
}

// Handle processes a split PDF request
func (h *SplitHandler) Handle(c *fiber.Ctx) error {
	var req SplitRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, "Invalid request body")
	}

	// Validate required fields
	if req.FileID == "" {
		return response.ValidationError(c, map[string]string{
			"fileId": "File ID is required",
		})
	}

	if req.Mode == "" {
		req.Mode = "pages" // Default to split into individual pages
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

	// Create split options
	options := model.SplitOptions{
		Pages: req.Pages,
		Mode:  req.Mode,
	}
	optionsJSON, _ := json.Marshal(options)

	// Create job
	job, err := h.jobRepo.Create(c.Context(), &model.JobCreate{
		UserID:     userID,
		Type:       model.JobTypeSplit,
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
		"mode":    req.Mode,
		"pages":   req.Pages,
	}

	_, err = queue.Enqueue(c.Context(), queue.TypePDFSplit, taskPayload, queueOpts)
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
