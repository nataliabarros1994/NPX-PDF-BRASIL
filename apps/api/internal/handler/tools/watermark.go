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

// WatermarkHandler handles watermark operations
type WatermarkHandler struct {
	jobRepo  *postgres.JobRepository
	fileRepo *postgres.FileRepository
}

// NewWatermarkHandler creates a new watermark handler
func NewWatermarkHandler(jobRepo *postgres.JobRepository, fileRepo *postgres.FileRepository) *WatermarkHandler {
	return &WatermarkHandler{
		jobRepo:  jobRepo,
		fileRepo: fileRepo,
	}
}

// WatermarkRequest represents a watermark request
type WatermarkRequest struct {
	FileID   string `json:"fileId" validate:"required"`
	Text     string `json:"text"`              // Text watermark (mutually exclusive with imageFileId)
	ImageID  string `json:"imageFileId"`       // Image watermark file ID
	Position string `json:"position"`          // "center", "diagonal", "top", "bottom"
	Opacity  int    `json:"opacity"`           // 0-100
	Scale    int    `json:"scale"`             // Scale percentage for image watermark
	Rotation int    `json:"rotation"`          // Rotation angle (0, 45, 90, etc.)
	Pages    string `json:"pages"`             // "all" or specific pages like "1,3,5-7"
}

// Handle processes a watermark request
func (h *WatermarkHandler) Handle(c *fiber.Ctx) error {
	var req WatermarkRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, "Invalid request body")
	}

	if req.FileID == "" {
		return response.ValidationError(c, map[string]string{
			"fileId": "File ID is required",
		})
	}

	if req.Text == "" && req.ImageID == "" {
		return response.ValidationError(c, map[string]string{
			"text": "Either text or imageFileId is required",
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

	// If image watermark, validate the image file
	var imageFileID *uuid.UUID
	if req.ImageID != "" {
		imgID, err := uuid.Parse(req.ImageID)
		if err != nil {
			return response.BadRequest(c, "Invalid image file ID")
		}
		imageFile, err := h.fileRepo.GetByID(c.Context(), imgID)
		if err != nil {
			return response.InternalError(c, "Failed to retrieve image file")
		}
		if imageFile == nil {
			return response.NotFound(c, "Image file not found")
		}
		if !imageFile.IsImage() {
			return response.BadRequest(c, "Watermark image must be an image file (JPEG, PNG, WebP)")
		}
		imageFileID = &imgID
	}

	// Set defaults
	if req.Position == "" {
		req.Position = "diagonal"
	}
	if req.Opacity == 0 {
		req.Opacity = 50
	}
	if req.Scale == 0 {
		req.Scale = 100
	}
	if req.Pages == "" {
		req.Pages = "all"
	}

	// Create job options
	options := map[string]interface{}{
		"text":     req.Text,
		"position": req.Position,
		"opacity":  req.Opacity,
		"scale":    req.Scale,
		"rotation": req.Rotation,
		"pages":    req.Pages,
	}
	if imageFileID != nil {
		options["imageFileId"] = imageFileID.String()
	}
	optionsJSON, _ := json.Marshal(options)

	// Create job
	job, err := h.jobRepo.Create(c.Context(), &model.JobCreate{
		UserID:     userID,
		Type:       model.JobTypeWatermark,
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
		"text":     req.Text,
		"position": req.Position,
		"opacity":  req.Opacity,
		"scale":    req.Scale,
		"rotation": req.Rotation,
		"pages":    req.Pages,
	}
	if imageFileID != nil {
		taskPayload["image_file_id"] = imageFileID.String()
	}

	_, err = queue.Enqueue(c.Context(), queue.TypeWatermark, taskPayload, queueOpts)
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
