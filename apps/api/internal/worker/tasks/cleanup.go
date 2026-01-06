package tasks

import (
	"context"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/hibiken/asynq"
)

// TypeCleanup is the task type for file cleanup
const TypeCleanup = "system:cleanup"

// HandleCleanup processes file cleanup tasks
func HandleCleanup(ctx context.Context, task *asynq.Task) error {
	log.Println("[Cleanup] Starting file cleanup task...")

	// Check if task context is initialized
	if taskCtx == nil {
		log.Println("[Cleanup] Task context not initialized, skipping cleanup")
		return nil
	}

	// Get expired files (limit to 100 at a time to avoid memory issues)
	expiredFiles, err := taskCtx.FileRepo.GetExpiredFiles(ctx, 100)
	if err != nil {
		log.Printf("[Cleanup] Error getting expired files: %v", err)
		return nil // Don't fail the task, just log and continue
	}

	if len(expiredFiles) == 0 {
		log.Println("[Cleanup] No expired files to clean up")
		return nil
	}

	log.Printf("[Cleanup] Found %d expired files to clean up", len(expiredFiles))

	// Delete each expired file
	deletedCount := 0
	errorCount := 0

	for _, file := range expiredFiles {
		// Delete from storage
		if file.StoragePath != "" {
			if err := os.Remove(file.StoragePath); err != nil {
				if !os.IsNotExist(err) {
					log.Printf("[Cleanup] Error deleting file %s from storage: %v", file.ID, err)
					errorCount++
					continue
				}
				// File doesn't exist, that's fine - still delete from DB
			}
		}

		// Delete from database
		if err := taskCtx.FileRepo.Delete(ctx, file.ID); err != nil {
			log.Printf("[Cleanup] Error deleting file %s from database: %v", file.ID, err)
			errorCount++
			continue
		}

		deletedCount++
	}

	log.Printf("[Cleanup] Cleanup complete: deleted %d files, %d errors", deletedCount, errorCount)

	// Also clean up temp files older than 2 hours
	cleanupTempFiles()

	return nil
}

// cleanupTempFiles removes temporary files from the uploads directory
func cleanupTempFiles() {
	if taskCtx == nil || taskCtx.Config == nil {
		return
	}

	uploadDir := taskCtx.Config.Storage.UploadDir
	if uploadDir == "" {
		uploadDir = "./uploads"
	}

	tempDir := filepath.Join(uploadDir, "temp")
	if _, err := os.Stat(tempDir); os.IsNotExist(err) {
		return
	}

	maxAge := 2 * time.Hour
	cutoff := time.Now().Add(-maxAge)
	deletedCount := 0

	err := filepath.Walk(tempDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil // Skip files we can't access
		}

		if info.IsDir() {
			return nil
		}

		if info.ModTime().Before(cutoff) {
			if err := os.Remove(path); err != nil {
				log.Printf("[Cleanup] Error removing temp file %s: %v", path, err)
			} else {
				deletedCount++
			}
		}

		return nil
	})

	if err != nil {
		log.Printf("[Cleanup] Error walking temp directory: %v", err)
	}

	if deletedCount > 0 {
		log.Printf("[Cleanup] Removed %d temp files", deletedCount)
	}
}
