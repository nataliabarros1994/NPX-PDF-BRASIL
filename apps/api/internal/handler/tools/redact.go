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

// RedactHandler handles PDF redaction operations
type RedactHandler struct {
	jobRepo  *postgres.JobRepository
	fileRepo *postgres.FileRepository
}

// NewRedactHandler creates a new redact handler
func NewRedactHandler(jobRepo *postgres.JobRepository, fileRepo *postgres.FileRepository) *RedactHandler {
	return &RedactHandler{
		jobRepo:  jobRepo,
		fileRepo: fileRepo,
	}
}

// RedactionArea represents a single area to redact
type RedactionArea struct {
	Page   int     `json:"page"`   // Page number (1-indexed)
	X      float64 `json:"x"`      // X position (0-1 relative to page width)
	Y      float64 `json:"y"`      // Y position (0-1 relative to page height)
	Width  float64 `json:"width"`  // Width (0-1 relative to page width)
	Height float64 `json:"height"` // Height (0-1 relative to page height)
}

// RedactRequest represents a redact request
type RedactRequest struct {
	FileID      string          `json:"fileId" validate:"required"`
	Areas       []RedactionArea `json:"areas" validate:"required,min=1"`
	SearchText  string          `json:"searchText"`  // Optional: text to search and redact
	Color       string          `json:"color"`       // Redaction color (default: black)
	RemoveText  bool            `json:"removeText"`  // Whether to remove underlying text (default: true)
}

// Handle processes a redact request
func (h *RedactHandler) Handle(c *fiber.Ctx) error {
	var req RedactRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, "Invalid request body")
	}

	if req.FileID == "" {
		return response.ValidationError(c, map[string]string{
			"fileId": "File ID is required",
		})
	}

	// Must have either areas or search text
	if len(req.Areas) == 0 && req.SearchText == "" {
		return response.ValidationError(c, map[string]string{
			"areas": "At least one redaction area or search text is required",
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
	if req.Color == "" {
		req.Color = "black"
	}

	// Create job options
	options := map[string]interface{}{
		"areas":       req.Areas,
		"search_text": req.SearchText,
		"color":       req.Color,
		"remove_text": req.RemoveText,
	}
	optionsJSON, _ := json.Marshal(options)

	// Create job
	job, err := h.jobRepo.Create(c.Context(), &model.JobCreate{
		UserID:     userID,
		Type:       model.JobTypeRedact,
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

	// Serialize areas for payload
	areasJSON, _ := json.Marshal(req.Areas)

	taskPayload := map[string]interface{}{
		"job_id":      job.ID.String(),
		"file_id":     req.FileID,
		"areas":       string(areasJSON),
		"search_text": req.SearchText,
		"color":       req.Color,
		"remove_text": req.RemoveText,
	}

	_, err = queue.Enqueue(c.Context(), queue.TypeRedact, taskPayload, queueOpts)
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
