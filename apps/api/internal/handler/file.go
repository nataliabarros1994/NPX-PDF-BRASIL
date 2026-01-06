package handler

import (
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"github.com/pdfbrasil/api/internal/config"
	"github.com/pdfbrasil/api/internal/model"
	"github.com/pdfbrasil/api/internal/repository/postgres"
	"github.com/pdfbrasil/api/pkg/response"
)

// FileHandler handles file upload and download operations
type FileHandler struct {
	fileRepo *postgres.FileRepository
	cfg      *config.Config
}

// NewFileHandler creates a new file handler
func NewFileHandler(fileRepo *postgres.FileRepository, cfg *config.Config) *FileHandler {
	return &FileHandler{
		fileRepo: fileRepo,
		cfg:      cfg,
	}
}

// Magic bytes for file type validation
var fileMagicBytes = map[string][]byte{
	"application/pdf": {0x25, 0x50, 0x44, 0x46}, // %PDF
	"image/jpeg":      {0xFF, 0xD8, 0xFF},       // JPEG
	"image/png":       {0x89, 0x50, 0x4E, 0x47}, // PNG
	"image/webp":      {0x52, 0x49, 0x46, 0x46}, // RIFF (WebP starts with RIFF)
	// Office Open XML formats (DOCX, XLSX, PPTX) are ZIP files
	"application/vnd.openxmlformats-officedocument.wordprocessingml.document":   {0x50, 0x4B, 0x03, 0x04}, // PK (ZIP)
	"application/vnd.openxmlformats-officedocument.spreadsheetml.sheet":         {0x50, 0x4B, 0x03, 0x04}, // PK (ZIP)
	"application/vnd.openxmlformats-officedocument.presentationml.presentation": {0x50, 0x4B, 0x03, 0x04}, // PK (ZIP)
	// Legacy Office formats (DOC, XLS, PPT) are OLE Compound Documents
	"application/msword":        {0xD0, 0xCF, 0x11, 0xE0}, // OLE header
	"application/vnd.ms-excel":  {0xD0, 0xCF, 0x11, 0xE0}, // OLE header
	"application/vnd.ms-powerpoint": {0xD0, 0xCF, 0x11, 0xE0}, // OLE header
	// OpenDocument formats are also ZIP files
	"application/vnd.oasis.opendocument.text":         {0x50, 0x4B, 0x03, 0x04}, // PK (ZIP)
	"application/vnd.oasis.opendocument.spreadsheet":  {0x50, 0x4B, 0x03, 0x04}, // PK (ZIP)
	"application/vnd.oasis.opendocument.presentation": {0x50, 0x4B, 0x03, 0x04}, // PK (ZIP)
}

// validateFileMagicBytes validates that file content matches the claimed MIME type
func validateFileMagicBytes(content []byte, mimeType string) bool {
	magic, ok := fileMagicBytes[mimeType]
	if !ok {
		return false
	}

	if len(content) < len(magic) {
		return false
	}

	for i, b := range magic {
		if content[i] != b {
			return false
		}
	}

	// Additional check for WebP: must have WEBP at offset 8
	if mimeType == "image/webp" && len(content) >= 12 {
		webp := []byte{0x57, 0x45, 0x42, 0x50} // WEBP
		for i, b := range webp {
			if content[8+i] != b {
				return false
			}
		}
	}

	return true
}

// sanitizeFilenameForStorage sanitizes a filename for storage
// Removes dangerous characters while preserving the original name as much as possible
func sanitizeFilenameForStorage(filename string) string {
	// Remove path separators
	filename = strings.ReplaceAll(filename, "/", "_")
	filename = strings.ReplaceAll(filename, "\\", "_")

	// Remove null bytes and control characters
	filename = strings.Map(func(r rune) rune {
		if r < 32 || r == 127 || r == 0 {
			return '_'
		}
		return r
	}, filename)

	// Remove characters that are problematic for filesystems
	dangerousChars := regexp.MustCompile(`[<>:"|?*]`)
	filename = dangerousChars.ReplaceAllString(filename, "_")

	// Limit length
	if len(filename) > 255 {
		ext := filepath.Ext(filename)
		base := filename[:255-len(ext)]
		filename = base + ext
	}

	// Ensure filename is not empty
	if strings.TrimSpace(filename) == "" {
		filename = "unnamed"
	}

	return strings.TrimSpace(filename)
}

// sanitizeFilenameForHeader sanitizes a filename for use in Content-Disposition header
// to prevent header injection attacks
func sanitizeFilenameForHeader(filename string) string {
	// First apply storage sanitization
	filename = sanitizeFilenameForStorage(filename)

	// Additional sanitization for HTTP headers - remove CR/LF
	filename = strings.ReplaceAll(filename, "\r", "")
	filename = strings.ReplaceAll(filename, "\n", "")

	// URL encode for RFC 5987 compatibility
	return url.PathEscape(filename)
}

// Upload handles file uploads
func (h *FileHandler) Upload(c *fiber.Ctx) error {
	// Get file from form
	fileHeader, err := c.FormFile("file")
	if err != nil {
		return response.BadRequest(c, "No file provided")
	}

	// Get user ID from context (if authenticated)
	var userID *uuid.UUID
	if id, ok := c.Locals("userID").(uuid.UUID); ok {
		userID = &id
	}

	// Determine limits based on user premium status
	limits := model.FreeLimits
	if isPremium, ok := c.Locals("isPremium").(bool); ok && isPremium {
		limits = model.PremiumLimits
	}

	// Validate file size
	if fileHeader.Size > limits.FileSizeBytes {
		return response.TooLarge(c, fmt.Sprintf("File exceeds maximum size of %d MB", limits.FileSizeBytes/(1024*1024)))
	}

	// Validate MIME type from header
	mimeType := fileHeader.Header.Get("Content-Type")
	if !model.AllowedMIMETypes[mimeType] {
		return response.UnsupportedType(c, "Unsupported file type. Allowed: PDF, images (JPEG, PNG, WebP), and Office documents (Word, Excel, PowerPoint)")
	}

	// Open uploaded file to validate magic bytes
	src, err := fileHeader.Open()
	if err != nil {
		return response.InternalError(c, "Failed to open uploaded file")
	}
	defer src.Close()

	// Read first 12 bytes for magic byte validation
	magicBytes := make([]byte, 12)
	n, err := src.Read(magicBytes)
	if err != nil && err != io.EOF {
		return response.InternalError(c, "Failed to read file")
	}
	magicBytes = magicBytes[:n]

	// Security: Validate file content matches claimed MIME type
	if !validateFileMagicBytes(magicBytes, mimeType) {
		return response.BadRequest(c, "File content does not match the claimed file type")
	}

	// Reset file reader to beginning
	if _, err := src.Seek(0, 0); err != nil {
		return response.InternalError(c, "Failed to process file")
	}

	// Sanitize filename for storage
	sanitizedFilename := sanitizeFilenameForStorage(fileHeader.Filename)

	// Generate storage path (relative path without base dir - base dir is added by storage.GetFullPath)
	fileID := uuid.New()
	ext := filepath.Ext(sanitizedFilename)
	storagePath := filepath.Join(
		time.Now().Format("2006/01/02"),
		fileID.String()+ext,
	)

	// Build full path for file operations
	fullStoragePath := filepath.Join(h.cfg.Storage.UploadDir, storagePath)

	// Ensure directory exists with secure permissions
	dir := filepath.Dir(fullStoragePath)
	if err := os.MkdirAll(dir, 0750); err != nil { // #nosec G301 - secure permissions
		return response.InternalError(c, "Failed to create storage directory")
	}

	// Create destination file with secure permissions
	dst, err := os.OpenFile(fullStoragePath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0600) // #nosec G304 - path from internal storage
	if err != nil {
		return response.InternalError(c, "Failed to create file")
	}
	defer dst.Close()

	// Copy file contents
	if _, err := io.Copy(dst, src); err != nil {
		if removeErr := os.Remove(fullStoragePath); removeErr != nil {
			// Log cleanup failure but don't change response
			_ = removeErr
		}
		return response.InternalError(c, "Failed to save file")
	}

	// Calculate expiration time
	expiresAt := time.Now().Add(time.Duration(limits.FileRetentionMins) * time.Minute)

	// Create file record in database with sanitized filename (storagePath is relative)
	file, err := h.fileRepo.Create(c.Context(), &model.FileCreate{
		UserID:       userID,
		OriginalName: sanitizedFilename,
		StoragePath:  storagePath,
		MimeType:     mimeType,
		SizeBytes:    fileHeader.Size,
		ExpiresAt:    expiresAt,
	})
	if err != nil {
		if removeErr := os.Remove(fullStoragePath); removeErr != nil {
			// Log cleanup failure but don't change response
			_ = removeErr
		}
		return response.InternalError(c, "Failed to save file record")
	}

	return response.Created(c, file.ToResponse())
}

// GetByID retrieves a file by ID
func (h *FileHandler) GetByID(c *fiber.Ctx) error {
	idParam := c.Params("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		return response.BadRequest(c, "Invalid file ID")
	}

	file, err := h.fileRepo.GetByID(c.Context(), id)
	if err != nil {
		return response.InternalError(c, "Failed to retrieve file")
	}
	if file == nil {
		return response.NotFound(c, "File not found")
	}

	// Security: Verify file ownership
	// Files belonging to a user can only be accessed by that user
	if file.UserID != nil {
		userID, hasUser := c.Locals("userID").(uuid.UUID)
		if !hasUser {
			return response.NotFound(c, "File not found")
		}
		if *file.UserID != userID {
			return response.NotFound(c, "File not found")
		}
	}

	// Check if expired
	if file.IsExpired() {
		return response.NotFound(c, "File has expired")
	}

	return response.OK(c, file.ToResponse())
}

// Download handles file downloads
func (h *FileHandler) Download(c *fiber.Ctx) error {
	idParam := c.Params("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		return response.BadRequest(c, "Invalid file ID")
	}

	file, err := h.fileRepo.GetByID(c.Context(), id)
	if err != nil {
		return response.InternalError(c, "Failed to retrieve file")
	}
	if file == nil {
		return response.NotFound(c, "File not found")
	}

	// Security: Verify file ownership for download
	// Files belonging to a user can only be downloaded by that user
	// Anonymous files can be downloaded by anyone with the ID
	if file.UserID != nil {
		userID, hasUser := c.Locals("userID").(uuid.UUID)
		if !hasUser {
			return response.NotFound(c, "File not found")
		}
		if *file.UserID != userID {
			return response.NotFound(c, "File not found")
		}
	}

	// Check if expired
	if file.IsExpired() {
		return response.NotFound(c, "File has expired")
	}

	// Build full path for file operations
	fullStoragePath := filepath.Join(h.cfg.Storage.UploadDir, file.StoragePath)

	// Check if file exists on disk
	if _, err := os.Stat(fullStoragePath); os.IsNotExist(err) {
		return response.NotFound(c, "File not found on storage")
	}

	// Set headers for download with sanitized filename to prevent header injection
	sanitizedName := sanitizeFilenameForHeader(file.OriginalName)
	// Use RFC 5987 encoding for non-ASCII filenames
	c.Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"; filename*=UTF-8''%s", sanitizedName, sanitizedName))
	c.Set("Content-Type", file.MimeType)

	return c.SendFile(fullStoragePath)
}

// Delete handles file deletion
func (h *FileHandler) Delete(c *fiber.Ctx) error {
	idParam := c.Params("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		return response.BadRequest(c, "Invalid file ID")
	}

	file, err := h.fileRepo.GetByID(c.Context(), id)
	if err != nil {
		return response.InternalError(c, "Failed to retrieve file")
	}
	if file == nil {
		return response.NotFound(c, "File not found")
	}

	// Security: Check file ownership - users can only delete their own files
	userID, hasUser := c.Locals("userID").(uuid.UUID)

	// If file has an owner, verify the requester is the owner
	if file.UserID != nil {
		if !hasUser {
			return response.Unauthorized(c, "Authentication required to delete this file")
		}
		if *file.UserID != userID {
			return response.Forbidden(c, "You can only delete your own files")
		}
	}
	// Anonymous files (no owner) can be deleted by anyone with the ID
	// This is by design for the free tier workflow

	// Build full path for file operations
	fullStoragePath := filepath.Join(h.cfg.Storage.UploadDir, file.StoragePath)

	// Delete from storage
	if err := os.Remove(fullStoragePath); err != nil && !os.IsNotExist(err) {
		return response.InternalError(c, "Failed to delete file from storage")
	}

	// Delete from database
	if err := h.fileRepo.Delete(c.Context(), id); err != nil {
		return response.InternalError(c, "Failed to delete file record")
	}

	return response.NoContent(c)
}
