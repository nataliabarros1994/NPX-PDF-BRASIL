package storage

import (
	"context"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/pdfbrasil/api/internal/config"
)

// Storage defines the interface for file storage operations
type Storage interface {
	// Save stores a file and returns the storage path
	Save(ctx context.Context, reader io.Reader, filename string) (string, error)
	// Get retrieves a file by its storage path
	Get(ctx context.Context, path string) (io.ReadCloser, error)
	// Delete removes a file by its storage path
	Delete(ctx context.Context, path string) error
	// Exists checks if a file exists
	Exists(ctx context.Context, path string) (bool, error)
	// GetURL returns a URL for downloading the file (for S3, returns presigned URL)
	GetURL(ctx context.Context, path string, expiry time.Duration) (string, error)
}

// LocalStorage implements Storage interface for local filesystem
type LocalStorage struct {
	basePath string
	baseURL  string
}

// NewLocalStorage creates a new local storage instance
func NewLocalStorage(cfg *config.Config) (*LocalStorage, error) {
	basePath := cfg.Storage.UploadDir
	if basePath == "" {
		basePath = "./uploads"
	}

	// Create base directory if it doesn't exist (0750 for secure permissions)
	if err := os.MkdirAll(basePath, 0750); err != nil { // #nosec G301 - using secure 0750
		return nil, fmt.Errorf("failed to create storage directory: %w", err)
	}

	// Create subdirectories for organization
	subdirs := []string{"processed", "temp"}
	for _, dir := range subdirs {
		if err := os.MkdirAll(filepath.Join(basePath, dir), 0750); err != nil { // #nosec G301 - using secure 0750
			return nil, fmt.Errorf("failed to create %s directory: %w", dir, err)
		}
	}

	// Build base URL from API config
	baseURL := fmt.Sprintf("http://%s:%s", cfg.API.Host, cfg.API.Port)
	if cfg.Environment == "production" {
		baseURL = "https://api.pdfbrasil.com.br"
	}

	return &LocalStorage{
		basePath: basePath,
		baseURL:  baseURL,
	}, nil
}

// Save stores a file to local filesystem
func (s *LocalStorage) Save(ctx context.Context, reader io.Reader, filename string) (string, error) {
	// Generate unique path: YYYY/MM/DD/uuid_filename (basePath already contains the root dir)
	now := time.Now()
	dateDir := filepath.Join(
		fmt.Sprintf("%d", now.Year()),
		fmt.Sprintf("%02d", now.Month()),
		fmt.Sprintf("%02d", now.Day()),
	)

	fullDir := filepath.Join(s.basePath, dateDir)
	if err := os.MkdirAll(fullDir, 0750); err != nil { // #nosec G301 - using secure 0750
		return "", fmt.Errorf("failed to create date directory: %w", err)
	}

	// Generate unique filename (sanitize extension)
	ext := filepath.Ext(filename)
	uniqueName := fmt.Sprintf("%s%s", uuid.New().String(), ext)
	storagePath := filepath.Join(dateDir, uniqueName)
	fullPath := filepath.Join(s.basePath, storagePath)

	// Validate path is within base directory (prevent path traversal)
	if err := s.validatePath(fullPath); err != nil {
		return "", err
	}

	// Create file with secure permissions (0600)
	file, err := os.OpenFile(fullPath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0600) // #nosec G304 - path validated
	if err != nil {
		return "", fmt.Errorf("failed to create file: %w", err)
	}
	defer file.Close()

	// Copy content
	if _, err := io.Copy(file, reader); err != nil {
		if removeErr := os.Remove(fullPath); removeErr != nil {
			log.Printf("Failed to cleanup file after error: %v", removeErr)
		}
		return "", fmt.Errorf("failed to write file: %w", err)
	}

	return storagePath, nil
}

// SaveProcessed stores a processed file to the processed directory
func (s *LocalStorage) SaveProcessed(ctx context.Context, reader io.Reader, filename string) (string, error) {
	now := time.Now()
	dateDir := filepath.Join(
		"processed",
		fmt.Sprintf("%d", now.Year()),
		fmt.Sprintf("%02d", now.Month()),
		fmt.Sprintf("%02d", now.Day()),
	)

	fullDir := filepath.Join(s.basePath, dateDir)
	if err := os.MkdirAll(fullDir, 0750); err != nil { // #nosec G301 - using secure 0750
		return "", fmt.Errorf("failed to create date directory: %w", err)
	}

	ext := filepath.Ext(filename)
	uniqueName := fmt.Sprintf("%s%s", uuid.New().String(), ext)
	storagePath := filepath.Join(dateDir, uniqueName)
	fullPath := filepath.Join(s.basePath, storagePath)

	// Validate path is within base directory
	if err := s.validatePath(fullPath); err != nil {
		return "", err
	}

	// Create file with secure permissions (0600)
	file, err := os.OpenFile(fullPath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0600) // #nosec G304 - path validated
	if err != nil {
		return "", fmt.Errorf("failed to create file: %w", err)
	}
	defer file.Close()

	if _, err := io.Copy(file, reader); err != nil {
		if removeErr := os.Remove(fullPath); removeErr != nil {
			log.Printf("Failed to cleanup file after error: %v", removeErr)
		}
		return "", fmt.Errorf("failed to write file: %w", err)
	}

	return storagePath, nil
}

// validatePath ensures the path is within the base directory
func (s *LocalStorage) validatePath(path string) error {
	absBase, err := filepath.Abs(s.basePath)
	if err != nil {
		return fmt.Errorf("failed to resolve base path: %w", err)
	}

	absPath, err := filepath.Abs(path)
	if err != nil {
		return fmt.Errorf("failed to resolve path: %w", err)
	}

	// Check for null bytes (path traversal attack)
	if strings.Contains(absPath, "\x00") {
		return fmt.Errorf("invalid path: contains null bytes")
	}

	// Ensure path is within base directory
	cleanBase := filepath.Clean(absBase)
	cleanPath := filepath.Clean(absPath)

	if !strings.HasPrefix(cleanPath, cleanBase+string(filepath.Separator)) && cleanPath != cleanBase {
		return fmt.Errorf("path traversal detected")
	}

	return nil
}

// Get retrieves a file from local filesystem
func (s *LocalStorage) Get(ctx context.Context, path string) (io.ReadCloser, error) {
	fullPath := filepath.Join(s.basePath, path)

	// Validate path is within base directory
	if err := s.validatePath(fullPath); err != nil {
		return nil, err
	}

	file, err := os.Open(fullPath) // #nosec G304 - path validated above
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("file not found: %s", path)
		}
		return nil, fmt.Errorf("failed to open file: %w", err)
	}

	return file, nil
}

// GetFullPath returns the full filesystem path
func (s *LocalStorage) GetFullPath(path string) string {
	return filepath.Join(s.basePath, path)
}

// Delete removes a file from local filesystem
func (s *LocalStorage) Delete(ctx context.Context, path string) error {
	fullPath := filepath.Join(s.basePath, path)

	if err := os.Remove(fullPath); err != nil {
		if os.IsNotExist(err) {
			return nil // Already deleted, not an error
		}
		return fmt.Errorf("failed to delete file: %w", err)
	}

	return nil
}

// Exists checks if a file exists on local filesystem
func (s *LocalStorage) Exists(ctx context.Context, path string) (bool, error) {
	fullPath := filepath.Join(s.basePath, path)

	_, err := os.Stat(fullPath)
	if err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, fmt.Errorf("failed to check file: %w", err)
	}

	return true, nil
}

// GetURL returns a download URL for the file
func (s *LocalStorage) GetURL(ctx context.Context, path string, expiry time.Duration) (string, error) {
	// For local storage, return direct download path
	// In production with S3, this would return a presigned URL
	return fmt.Sprintf("%s/api/v1/downloads/%s", s.baseURL, filepath.Base(path)), nil
}

// GetSize returns the size of a file in bytes
func (s *LocalStorage) GetSize(path string) (int64, error) {
	fullPath := filepath.Join(s.basePath, path)

	info, err := os.Stat(fullPath)
	if err != nil {
		return 0, fmt.Errorf("failed to get file info: %w", err)
	}

	return info.Size(), nil
}

// CreateTempFile creates a temporary file and returns its path
func (s *LocalStorage) CreateTempFile(prefix, suffix string) (string, *os.File, error) {
	tempDir := filepath.Join(s.basePath, "temp")

	file, err := os.CreateTemp(tempDir, prefix+"*"+suffix)
	if err != nil {
		return "", nil, fmt.Errorf("failed to create temp file: %w", err)
	}

	return file.Name(), file, nil
}

// CleanupTemp removes old temporary files (older than maxAge)
func (s *LocalStorage) CleanupTemp(maxAge time.Duration) error {
	tempDir := filepath.Join(s.basePath, "temp")
	cutoff := time.Now().Add(-maxAge)

	return filepath.Walk(tempDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if !info.IsDir() && info.ModTime().Before(cutoff) {
			if removeErr := os.Remove(path); removeErr != nil {
				log.Printf("Failed to remove temp file %s: %v", path, removeErr)
			}
		}

		return nil
	})
}
