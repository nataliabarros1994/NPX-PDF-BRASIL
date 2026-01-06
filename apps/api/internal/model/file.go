package model

import (
	"fmt"
	"path/filepath"
	"time"

	"github.com/google/uuid"
)

// File represents an uploaded file
type File struct {
	ID           uuid.UUID  `json:"id"`
	UserID       *uuid.UUID `json:"user_id,omitempty"`
	OriginalName string     `json:"original_name"`
	StoragePath  string     `json:"storage_path"`
	MimeType     string     `json:"mime_type"`
	SizeBytes    int64      `json:"size_bytes"`
	PageCount    *int       `json:"page_count,omitempty"` // Number of pages (PDFs only)
	ExpiresAt    time.Time  `json:"expires_at"`
	CreatedAt    time.Time  `json:"created_at"`
}

// FileCreate represents data for creating a new file record
type FileCreate struct {
	UserID       *uuid.UUID `json:"user_id,omitempty"`
	OriginalName string     `json:"original_name" validate:"required"`
	StoragePath  string     `json:"storage_path" validate:"required"`
	MimeType     string     `json:"mime_type" validate:"required"`
	SizeBytes    int64      `json:"size_bytes" validate:"required,gt=0"`
	PageCount    *int       `json:"page_count,omitempty"`
	ExpiresAt    time.Time  `json:"expires_at" validate:"required"`
}

// FileResponse is the public representation of a file
type FileResponse struct {
	ID           uuid.UUID `json:"id"`
	OriginalName string    `json:"original_name"`
	MimeType     string    `json:"mime_type"`
	SizeBytes    int64     `json:"size_bytes"`
	PageCount    *int      `json:"page_count,omitempty"`
	ExpiresAt    time.Time `json:"expires_at"`
}

// ToResponse converts File to FileResponse
func (f *File) ToResponse() FileResponse {
	return FileResponse{
		ID:           f.ID,
		OriginalName: f.OriginalName,
		MimeType:     f.MimeType,
		SizeBytes:    f.SizeBytes,
		PageCount:    f.PageCount,
		ExpiresAt:    f.ExpiresAt,
	}
}

// IsExpired returns true if the file has expired
func (f *File) IsExpired() bool {
	return time.Now().After(f.ExpiresAt)
}

// Extension returns the file extension
func (f *File) Extension() string {
	return filepath.Ext(f.OriginalName)
}

// Allowed MIME types
var AllowedMIMETypes = map[string]bool{
	// PDF
	"application/pdf": true,
	// Images
	"image/jpeg": true,
	"image/png":  true,
	"image/webp": true,
	// Word documents
	"application/msword": true,
	"application/vnd.openxmlformats-officedocument.wordprocessingml.document": true,
	"application/vnd.oasis.opendocument.text":                                 true,
	// Excel spreadsheets
	"application/vnd.ms-excel": true,
	"application/vnd.openxmlformats-officedocument.spreadsheetml.sheet": true,
	"application/vnd.oasis.opendocument.spreadsheet":                    true,
	// PowerPoint presentations
	"application/vnd.ms-powerpoint": true,
	"application/vnd.openxmlformats-officedocument.presentationml.presentation": true,
	"application/vnd.oasis.opendocument.presentation":                           true,
}

// IsPDF returns true if the file is a PDF
func (f *File) IsPDF() bool {
	return f.MimeType == "application/pdf"
}

// IsImage returns true if the file is an image
func (f *File) IsImage() bool {
	return f.MimeType == "image/jpeg" || f.MimeType == "image/png" || f.MimeType == "image/webp"
}

// IsWord returns true if the file is a Word document
func (f *File) IsWord() bool {
	return f.MimeType == "application/msword" ||
		f.MimeType == "application/vnd.openxmlformats-officedocument.wordprocessingml.document" ||
		f.MimeType == "application/vnd.oasis.opendocument.text"
}

// IsExcel returns true if the file is an Excel spreadsheet
func (f *File) IsExcel() bool {
	return f.MimeType == "application/vnd.ms-excel" ||
		f.MimeType == "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet" ||
		f.MimeType == "application/vnd.oasis.opendocument.spreadsheet"
}

// IsPowerPoint returns true if the file is a PowerPoint presentation
func (f *File) IsPowerPoint() bool {
	return f.MimeType == "application/vnd.ms-powerpoint" ||
		f.MimeType == "application/vnd.openxmlformats-officedocument.presentationml.presentation" ||
		f.MimeType == "application/vnd.oasis.opendocument.presentation"
}

// IsOfficeDocument returns true if the file is an Office document
func (f *File) IsOfficeDocument() bool {
	return f.IsWord() || f.IsExcel() || f.IsPowerPoint()
}

// GetOfficeType returns the Office type (word, excel, powerpoint) or empty string
func (f *File) GetOfficeType() string {
	if f.IsWord() {
		return "word"
	}
	if f.IsExcel() {
		return "excel"
	}
	if f.IsPowerPoint() {
		return "powerpoint"
	}
	return ""
}

// FormatSize returns a human-readable file size
func (f *File) FormatSize() string {
	const unit = 1024
	if f.SizeBytes < unit {
		return formatBytes(f.SizeBytes, "B")
	}

	units := []string{"KB", "MB", "GB", "TB"}
	div, exp := int64(unit), 0
	for n := f.SizeBytes / unit; n >= unit && exp < len(units)-1; n /= unit {
		div *= unit
		exp++
	}

	// Bounds check to prevent slice index out of range
	if exp >= len(units) {
		exp = len(units) - 1
	}

	return formatBytes(f.SizeBytes/div, units[exp])
}

func formatBytes(size int64, unit string) string {
	return fmt.Sprintf("%d %s", size, unit)
}
