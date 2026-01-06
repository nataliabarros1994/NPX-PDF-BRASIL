package handler

import (
	"fmt"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"github.com/pdfbrasil/api/internal/model"
	"github.com/pdfbrasil/api/internal/repository/postgres"
	"github.com/pdfbrasil/api/pkg/response"
)

// JobHandler handles job-related operations
type JobHandler struct {
	jobRepo  *postgres.JobRepository
	fileRepo *postgres.FileRepository
}

// NewJobHandler creates a new job handler
func NewJobHandler(jobRepo *postgres.JobRepository, fileRepo *postgres.FileRepository) *JobHandler {
	return &JobHandler{
		jobRepo:  jobRepo,
		fileRepo: fileRepo,
	}
}

// GetStatus retrieves the status of a job
func (h *JobHandler) GetStatus(c *fiber.Ctx) error {
	idParam := c.Params("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		return response.BadRequest(c, "Invalid job ID")
	}

	job, err := h.jobRepo.GetByID(c.Context(), id)
	if err != nil {
		return response.InternalError(c, "Failed to retrieve job")
	}
	if job == nil {
		return response.NotFound(c, "Job not found")
	}

	// Security: Verify job ownership
	// If job belongs to a user, only that user can access it
	// Anonymous jobs (user_id is nil) can be accessed by anyone with the job ID
	if job.UserID != nil {
		userID, hasUser := c.Locals("userID").(uuid.UUID)
		if !hasUser {
			// Job belongs to a user but requester is not authenticated
			return response.NotFound(c, "Job not found")
		}
		if *job.UserID != userID {
			// Job belongs to a different user - don't reveal it exists
			return response.NotFound(c, "Job not found")
		}
	}

	// Build response matching spec format
	resp := map[string]interface{}{
		"jobId":     job.ID.String(),
		"status":    job.Status,
		"progress":  job.Progress,
		"createdAt": job.CreatedAt,
	}

	// Add timing info
	if job.StartedAt != nil {
		resp["startedAt"] = job.StartedAt
	}
	if job.CompletedAt != nil {
		resp["completedAt"] = job.CompletedAt
	}

	// Add error message if failed
	if job.ErrorMessage != nil {
		resp["error"] = job.ErrorMessage
	}

	// Add download URL and result if completed
	if job.OutputFileID != nil {
		file, err := h.fileRepo.GetByID(c.Context(), *job.OutputFileID)
		if err == nil && file != nil && !file.IsExpired() {
			downloadURL := fmt.Sprintf("/api/v1/downloads/%s", job.OutputFileID.String())
			resp["downloadUrl"] = downloadURL
			resp["expiresAt"] = file.ExpiresAt

			// Add nested result object as per spec
			result := &model.JobResult{
				FileName:  file.OriginalName,
				FileSize:  file.SizeBytes,
				PageCount: file.PageCount,
			}
			resp["result"] = result
		}
	}

	return response.OK(c, resp)
}

// List retrieves jobs for the authenticated user
func (h *JobHandler) List(c *fiber.Ctx) error {
	// Get user ID from context
	userID, ok := c.Locals("userID").(uuid.UUID)
	if !ok {
		return response.Unauthorized(c, "Authentication required")
	}

	// Parse pagination
	limit := c.QueryInt("limit", 10)
	offset := c.QueryInt("offset", 0)

	if limit < 1 || limit > 100 {
		limit = 10
	}
	if offset < 0 {
		offset = 0
	}

	jobs, err := h.jobRepo.ListByUser(c.Context(), userID, limit, offset)
	if err != nil {
		return response.InternalError(c, "Failed to retrieve jobs")
	}

	// Build response with camelCase keys matching spec
	results := make([]map[string]interface{}, len(jobs))
	for i, job := range jobs {
		result := map[string]interface{}{
			"jobId":     job.ID.String(),
			"type":      job.Type,
			"status":    job.Status,
			"progress":  job.Progress,
			"createdAt": job.CreatedAt,
		}

		if job.OutputFileID != nil {
			result["downloadUrl"] = fmt.Sprintf("/api/v1/downloads/%s", job.OutputFileID.String())
		}

		results[i] = result
	}

	return response.OK(c, map[string]interface{}{
		"jobs":   results,
		"limit":  limit,
		"offset": offset,
	})
}

// Cancel cancels a pending or processing job
func (h *JobHandler) Cancel(c *fiber.Ctx) error {
	idParam := c.Params("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		return response.BadRequest(c, "Invalid job ID")
	}

	job, err := h.jobRepo.GetByID(c.Context(), id)
	if err != nil {
		return response.InternalError(c, "Failed to retrieve job")
	}
	if job == nil {
		return response.NotFound(c, "Job not found")
	}

	// Security: Verify job ownership before allowing cancellation
	if job.UserID != nil {
		userID, hasUser := c.Locals("userID").(uuid.UUID)
		if !hasUser {
			return response.NotFound(c, "Job not found")
		}
		if *job.UserID != userID {
			return response.NotFound(c, "Job not found")
		}
	}

	// Only allow cancellation of pending/processing jobs
	if job.IsComplete() {
		return response.BadRequest(c, "Cannot cancel a completed job")
	}

	// Mark job as failed (cancelled)
	if err := h.jobRepo.MarkFailed(c.Context(), id, "Cancelled by user"); err != nil {
		return response.InternalError(c, "Failed to cancel job")
	}

	// TODO: Cancel the Asynq task if possible

	return response.OK(c, map[string]interface{}{
		"jobId":   id.String(),
		"status":  "failed",
		"message": "Job cancelled",
	})
}

// CheckDailyLimit checks if user has exceeded daily operation limit
func (h *JobHandler) CheckDailyLimit(c *fiber.Ctx, userID *uuid.UUID, limit int) (bool, int, error) {
	if limit < 0 {
		// Unlimited
		return true, -1, nil
	}

	var count int
	var err error

	if userID != nil {
		count, err = h.jobRepo.GetUserJobsToday(c.Context(), *userID)
	} else {
		// For anonymous users, check by IP
		ip := c.IP()
		count, err = h.jobRepo.GetAnonymousJobsToday(c.Context(), ip)
	}

	if err != nil {
		return false, 0, err
	}

	remaining := limit - count
	if remaining <= 0 {
		return false, 0, nil
	}

	return true, remaining, nil
}

// RecordUsage records an operation for rate limiting
func (h *JobHandler) RecordUsage(c *fiber.Ctx, userID *uuid.UUID, toolType string, fileCount int, totalSize int64) error {
	// TODO: Insert into usage_logs table
	// For now, this is tracked through jobs table
	_ = time.Now() // Placeholder
	return nil
}
