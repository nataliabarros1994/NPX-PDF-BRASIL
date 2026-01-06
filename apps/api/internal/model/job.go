package model

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// JobStatus represents the current status of a job
type JobStatus string

const (
	JobStatusQueued     JobStatus = "queued"
	JobStatusProcessing JobStatus = "processing"
	JobStatusCompleted  JobStatus = "completed"
	JobStatusFailed     JobStatus = "failed"
)

// JobType represents the type of PDF operation
type JobType string

const (
	// Phase 1: MVP Tools
	JobTypeMerge      JobType = "merge"
	JobTypeSplit      JobType = "split"
	JobTypeCompress   JobType = "compress"
	JobTypeRotate     JobType = "rotate"
	JobTypePDFToImage JobType = "pdf-to-image"
	JobTypeImageToPDF JobType = "image-to-pdf"

	// Phase 2: Office Conversions
	JobTypeWordToPDF       JobType = "word-to-pdf"
	JobTypeExcelToPDF      JobType = "excel-to-pdf"
	JobTypePowerPointToPDF JobType = "powerpoint-to-pdf"
	JobTypePDFToWord       JobType = "pdf-to-word"
	JobTypePDFToExcel      JobType = "pdf-to-excel"
	JobTypePDFToPowerPoint JobType = "pdf-to-powerpoint"

	// Phase 3: Editing & Organization
	JobTypeWatermark   JobType = "watermark"
	JobTypePageNumbers JobType = "page-numbers"
	JobTypeOrganize    JobType = "organize"
	JobTypeCrop        JobType = "crop"

	// Phase 4: Security
	JobTypeProtect JobType = "protect"
	JobTypeUnlock  JobType = "unlock"
	JobTypeSign    JobType = "sign"
	JobTypeRedact  JobType = "redact"

	// Phase 5: Advanced
	JobTypeOCR       JobType = "ocr"
	JobTypePDFA      JobType = "pdfa"
	JobTypeRepair    JobType = "repair"
	JobTypeCompare   JobType = "compare"
	JobTypeHTMLToPDF JobType = "html-to-pdf"
)

// Job represents a PDF processing job
type Job struct {
	ID           uuid.UUID       `json:"id"`
	UserID       *uuid.UUID      `json:"user_id,omitempty"`
	Type         JobType         `json:"type"`
	Status       JobStatus       `json:"status"`
	Progress     int             `json:"progress"` // 0-100
	InputFiles   json.RawMessage `json:"input_files"`
	OutputFileID *uuid.UUID      `json:"output_file_id,omitempty"`
	Options      json.RawMessage `json:"options,omitempty"`
	ErrorMessage *string         `json:"error_message,omitempty"`
	StartedAt    *time.Time      `json:"started_at,omitempty"`
	CompletedAt  *time.Time      `json:"completed_at,omitempty"`
	CreatedAt    time.Time       `json:"created_at"`
	UpdatedAt    time.Time       `json:"updated_at"`
}

// JobCreate represents data for creating a new job
type JobCreate struct {
	UserID     *uuid.UUID      `json:"user_id,omitempty"`
	Type       JobType         `json:"type" validate:"required"`
	InputFiles []uuid.UUID     `json:"input_files" validate:"required,min=1"`
	Options    json.RawMessage `json:"options,omitempty"`
}

// JobUpdate represents data for updating a job
type JobUpdate struct {
	Status       *JobStatus `json:"status,omitempty"`
	Progress     *int       `json:"progress,omitempty"`
	OutputFileID *uuid.UUID `json:"output_file_id,omitempty"`
	ErrorMessage *string    `json:"error_message,omitempty"`
}

// JobResult contains file info for completed jobs
type JobResult struct {
	FileName  string `json:"fileName"`
	FileSize  int64  `json:"fileSize"`
	PageCount *int   `json:"pageCount,omitempty"`
}

// JobResponse is the public representation of a job
type JobResponse struct {
	ID          uuid.UUID  `json:"id"`
	Status      JobStatus  `json:"status"`
	Progress    int        `json:"progress"`
	DownloadURL *string    `json:"downloadUrl,omitempty"`
	ExpiresAt   *time.Time `json:"expiresAt,omitempty"`
	Result      *JobResult `json:"result,omitempty"`
	Error       *string    `json:"error,omitempty"`
	CreatedAt   time.Time  `json:"createdAt"`
}

// ToResponse converts Job to JobResponse
func (j *Job) ToResponse(downloadURL *string, expiresAt *time.Time, result *JobResult) JobResponse {
	return JobResponse{
		ID:          j.ID,
		Status:      j.Status,
		Progress:    j.Progress,
		DownloadURL: downloadURL,
		ExpiresAt:   expiresAt,
		Result:      result,
		Error:       j.ErrorMessage,
		CreatedAt:   j.CreatedAt,
	}
}

// IsComplete returns true if the job has finished (success or failure)
func (j *Job) IsComplete() bool {
	return j.Status == JobStatusCompleted || j.Status == JobStatusFailed
}

// MergeOptions represents options for merge operation
type MergeOptions struct {
	Order []int `json:"order,omitempty"` // File order
}

// SplitOptions represents options for split operation
type SplitOptions struct {
	Pages string `json:"pages"` // e.g., "1-3,5,7-10"
	Mode  string `json:"mode"`  // "ranges", "every", "extract"
}

// CompressOptions represents options for compress operation
type CompressOptions struct {
	Level string `json:"level"` // "low", "medium", "high"
}

// RotateOptions represents options for rotate operation
type RotateOptions struct {
	Angle int    `json:"angle"` // 90, 180, 270
	Pages string `json:"pages"` // "all" or specific pages
}

// PDFToImageOptions represents options for PDF to image conversion
type PDFToImageOptions struct {
	Format string `json:"format"` // "jpg", "png"
	DPI    int    `json:"dpi"`    // 72, 150, 300
}

// ImageToPDFOptions represents options for image to PDF conversion
type ImageToPDFOptions struct {
	PageSize string `json:"page_size"` // "a4", "letter", "original"
}
