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

// CropHandler handles PDF cropping operations
type CropHandler struct {
	jobRepo  *postgres.JobRepository
	fileRepo *postgres.FileRepository
}

// NewCropHandler creates a new crop handler
func NewCropHandler(jobRepo *postgres.JobRepository, fileRepo *postgres.FileRepository) *CropHandler {
	return &CropHandler{
		jobRepo:  jobRepo,
		fileRepo: fileRepo,
	}
}

// CropRequest represents a crop request
type CropRequest struct {
	FileID string  `json:"fileId" validate:"required"`
	Mode   string  `json:"mode"`   // "margins" or "box"
	// For margins mode (trim equal margins from all sides)
	Top    float64 `json:"top"`    // Top margin to remove (in points)
	Right  float64 `json:"right"`  // Right margin to remove
	Bottom float64 `json:"bottom"` // Bottom margin to remove
	Left   float64 `json:"left"`   // Left margin to remove
	// For box mode (define a specific crop box)
	X      float64 `json:"x"`      // X coordinate of crop box origin
	Y      float64 `json:"y"`      // Y coordinate of crop box origin
	Width  float64 `json:"width"`  // Width of crop box
	Height float64 `json:"height"` // Height of crop box
	Pages  string  `json:"pages"`  // "all" or specific pages like "1,3,5-7"
}

// Handle processes a crop request
func (h *CropHandler) Handle(c *fiber.Ctx) error {
	var req CropRequest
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

	// Get file and verify it's a PDF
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

	// Validate file type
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

	// Set defaults
	if req.Mode == "" {
		req.Mode = "margins"
	}
	if req.Pages == "" {
		req.Pages = "all"
	}

	// Create job options
	options := map[string]interface{}{
		"mode":   req.Mode,
		"top":    req.Top,
		"right":  req.Right,
		"bottom": req.Bottom,
		"left":   req.Left,
		"x":      req.X,
		"y":      req.Y,
		"width":  req.Width,
		"height": req.Height,
		"pages":  req.Pages,
	}
	optionsJSON, _ := json.Marshal(options)

	// Create job
	job, err := h.jobRepo.Create(c.Context(), &model.JobCreate{
		UserID:     userID,
		Type:       model.JobTypeCrop,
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
		"job_id": job.ID.String(),
		"file_id": req.FileID,
		"mode":   req.Mode,
		"top":    req.Top,
		"right":  req.Right,
		"bottom": req.Bottom,
		"left":   req.Left,
		"x":      req.X,
		"y":      req.Y,
		"width":  req.Width,
		"height": req.Height,
		"pages":  req.Pages,
	}

	_, err = queue.Enqueue(c.Context(), queue.TypeCrop, taskPayload, queueOpts)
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
