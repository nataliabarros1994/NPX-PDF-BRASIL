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

// SignHandler handles PDF electronic signature operations
type SignHandler struct {
	jobRepo  *postgres.JobRepository
	fileRepo *postgres.FileRepository
}

// NewSignHandler creates a new sign handler
func NewSignHandler(jobRepo *postgres.JobRepository, fileRepo *postgres.FileRepository) *SignHandler {
	return &SignHandler{
		jobRepo:  jobRepo,
		fileRepo: fileRepo,
	}
}

// SignRequest represents a sign request
type SignRequest struct {
	FileID          string  `json:"fileId" validate:"required"`
	SignatureType   string  `json:"signatureType"`   // "text", "draw", "image"
	SignatureText   string  `json:"signatureText"`   // For text signature
	SignatureFileID string  `json:"signatureFileId"` // For image signature (uploaded image file ID)
	SignatureData   string  `json:"signatureData"`   // For drawn signature (base64 PNG)
	Page            int     `json:"page"`            // Page number to place signature (1-indexed)
	X               float64 `json:"x"`               // X position (0-1 relative to page width)
	Y               float64 `json:"y"`               // Y position (0-1 relative to page height)
	Width           float64 `json:"width"`           // Width (0-1 relative to page width)
	Height          float64 `json:"height"`          // Height (0-1 relative to page height)
}

// Handle processes a sign request
func (h *SignHandler) Handle(c *fiber.Ctx) error {
	var req SignRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, "Invalid request body")
	}

	if req.FileID == "" {
		return response.ValidationError(c, map[string]string{
			"fileId": "File ID is required",
		})
	}

	// Validate signature type and required fields
	if req.SignatureType == "" {
		req.SignatureType = "text"
	}

	switch req.SignatureType {
	case "text":
		if req.SignatureText == "" {
			return response.ValidationError(c, map[string]string{
				"signatureText": "Signature text is required for text signature",
			})
		}
	case "image":
		if req.SignatureFileID == "" {
			return response.ValidationError(c, map[string]string{
				"signatureFileId": "Signature image file ID is required for image signature",
			})
		}
	case "draw":
		if req.SignatureData == "" {
			return response.ValidationError(c, map[string]string{
				"signatureData": "Signature data is required for drawn signature",
			})
		}
	default:
		return response.ValidationError(c, map[string]string{
			"signatureType": "Invalid signature type. Must be 'text', 'draw', or 'image'",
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
	if req.Page == 0 {
		req.Page = 1
	}
	if req.Width == 0 {
		req.Width = 0.2 // 20% of page width
	}
	if req.Height == 0 {
		req.Height = 0.05 // 5% of page height
	}

	// Create job options
	options := map[string]interface{}{
		"signature_type":    req.SignatureType,
		"signature_text":    req.SignatureText,
		"signature_file_id": req.SignatureFileID,
		"signature_data":    req.SignatureData,
		"page":              req.Page,
		"x":                 req.X,
		"y":                 req.Y,
		"width":             req.Width,
		"height":            req.Height,
	}
	optionsJSON, _ := json.Marshal(options)

	// Create job
	job, err := h.jobRepo.Create(c.Context(), &model.JobCreate{
		UserID:     userID,
		Type:       model.JobTypeSign,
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
		"job_id":            job.ID.String(),
		"file_id":           req.FileID,
		"signature_type":    req.SignatureType,
		"signature_text":    req.SignatureText,
		"signature_file_id": req.SignatureFileID,
		"signature_data":    req.SignatureData,
		"page":              req.Page,
		"x":                 req.X,
		"y":                 req.Y,
		"width":             req.Width,
		"height":            req.Height,
	}

	_, err = queue.Enqueue(c.Context(), queue.TypeSign, taskPayload, queueOpts)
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
