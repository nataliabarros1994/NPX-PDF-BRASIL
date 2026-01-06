package security

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// PathValidator validates file paths to prevent path traversal attacks
type PathValidator struct {
	allowedBasePaths []string
}

// NewPathValidator creates a new path validator with allowed base paths
func NewPathValidator(basePaths ...string) *PathValidator {
	cleaned := make([]string, 0, len(basePaths))
	for _, p := range basePaths {
		if abs, err := filepath.Abs(p); err == nil {
			cleaned = append(cleaned, filepath.Clean(abs))
		}
	}
	return &PathValidator{allowedBasePaths: cleaned}
}

// ValidatePath checks if a path is safe and within allowed base paths
// Returns the cleaned absolute path if valid, or an error if not
func (v *PathValidator) ValidatePath(path string) (string, error) {
	if path == "" {
		return "", fmt.Errorf("empty path")
	}

	// Get absolute path
	absPath, err := filepath.Abs(path)
	if err != nil {
		return "", fmt.Errorf("invalid path: %w", err)
	}

	// Clean the path to resolve any .. or . components
	cleanPath := filepath.Clean(absPath)

	// Check for null bytes (common injection technique)
	if strings.Contains(cleanPath, "\x00") {
		return "", fmt.Errorf("path contains null bytes")
	}

	// Check if path is within allowed base paths
	for _, basePath := range v.allowedBasePaths {
		if strings.HasPrefix(cleanPath, basePath+string(filepath.Separator)) || cleanPath == basePath {
			return cleanPath, nil
		}
	}

	return "", fmt.Errorf("path outside allowed directories")
}

// ValidatePathWithBase validates a path relative to a specific base directory
func ValidatePathWithBase(basePath, relativePath string) (string, error) {
	if relativePath == "" {
		return "", fmt.Errorf("empty path")
	}

	// Get absolute base path
	absBase, err := filepath.Abs(basePath)
	if err != nil {
		return "", fmt.Errorf("invalid base path: %w", err)
	}
	cleanBase := filepath.Clean(absBase)

	// Join and clean the full path
	fullPath := filepath.Join(cleanBase, relativePath)
	cleanPath := filepath.Clean(fullPath)

	// Check for null bytes
	if strings.Contains(cleanPath, "\x00") {
		return "", fmt.Errorf("path contains null bytes")
	}

	// Verify the result is still within the base directory
	if !strings.HasPrefix(cleanPath, cleanBase+string(filepath.Separator)) && cleanPath != cleanBase {
		return "", fmt.Errorf("path traversal detected")
	}

	return cleanPath, nil
}

// SafeOpen opens a file only if it's within the allowed base path
func SafeOpen(basePath, relativePath string) (*os.File, error) {
	cleanPath, err := ValidatePathWithBase(basePath, relativePath)
	if err != nil {
		return nil, err
	}
	return os.Open(cleanPath) // #nosec G304 - path validated above
}

// SafeCreate creates a file only if it's within the allowed base path
func SafeCreate(basePath, relativePath string) (*os.File, error) {
	cleanPath, err := ValidatePathWithBase(basePath, relativePath)
	if err != nil {
		return nil, err
	}
	return os.Create(cleanPath) // #nosec G304 - path validated above
}

// SafeMkdirAll creates directories only within allowed base path with secure permissions
func SafeMkdirAll(basePath, relativePath string) error {
	cleanPath, err := ValidatePathWithBase(basePath, relativePath)
	if err != nil {
		return err
	}
	return os.MkdirAll(cleanPath, 0750) // #nosec G301 - using secure permissions
}

// ValidateExecutablePath validates that an executable path is safe
// Only allows executables from known safe directories
func ValidateExecutablePath(execPath string) error {
	// List of allowed executable directories
	allowedDirs := []string{
		"/usr/bin",
		"/usr/local/bin",
		"/bin",
	}

	absPath, err := filepath.Abs(execPath)
	if err != nil {
		return fmt.Errorf("invalid executable path: %w", err)
	}

	cleanPath := filepath.Clean(absPath)
	dir := filepath.Dir(cleanPath)

	for _, allowed := range allowedDirs {
		if dir == allowed {
			return nil
		}
	}

	return fmt.Errorf("executable not in allowed directory: %s", dir)
}

// SanitizeFilename removes dangerous characters from filenames
func SanitizeFilename(filename string) string {
	// Remove path separators
	filename = strings.ReplaceAll(filename, "/", "_")
	filename = strings.ReplaceAll(filename, "\\", "_")
	filename = strings.ReplaceAll(filename, "..", "_")

	// Remove null bytes
	filename = strings.ReplaceAll(filename, "\x00", "")

	// Remove other dangerous characters
	dangerous := []string{"<", ">", ":", "\"", "|", "?", "*"}
	for _, c := range dangerous {
		filename = strings.ReplaceAll(filename, c, "_")
	}

	// Limit length
	if len(filename) > 255 {
		filename = filename[:255]
	}

	return strings.TrimSpace(filename)
}
