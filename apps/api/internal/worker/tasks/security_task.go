package tasks

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/hibiken/asynq"

	"github.com/pdfbrasil/api/internal/model"
	"github.com/pdfbrasil/api/internal/service/pdf"
)

// ProtectPayload contains data for protect task
type ProtectPayload struct {
	JobID         string `json:"job_id"`
	FileID        string `json:"file_id"`
	UserPassword  string `json:"user_password"`
	OwnerPassword string `json:"owner_password"`
	Permissions   string `json:"permissions"`
}

// UnlockPayload contains data for unlock task
type UnlockPayload struct {
	JobID    string `json:"job_id"`
	FileID   string `json:"file_id"`
	Password string `json:"password"`
}

// SignPayload contains data for sign task
type SignPayload struct {
	JobID           string  `json:"job_id"`
	FileID          string  `json:"file_id"`
	SignatureType   string  `json:"signature_type"`
	SignatureText   string  `json:"signature_text"`
	SignatureFileID string  `json:"signature_file_id"`
	SignatureData   string  `json:"signature_data"`
	Page            int     `json:"page"`
	X               float64 `json:"x"`
	Y               float64 `json:"y"`
	Width           float64 `json:"width"`
	Height          float64 `json:"height"`
}

// RedactPayload contains data for redact task
type RedactPayload struct {
	JobID      string `json:"job_id"`
	FileID     string `json:"file_id"`
	Areas      string `json:"areas"` // JSON array of RedactionArea
	SearchText string `json:"search_text"`
	Color      string `json:"color"`
	RemoveText bool   `json:"remove_text"`
}

// HandleProtect handles PDF protection tasks
func HandleProtect(ctx context.Context, t *asynq.Task) error {
	var payload ProtectPayload
	if err := json.Unmarshal(t.Payload(), &payload); err != nil {
		return fmt.Errorf("failed to unmarshal payload: %w", err)
	}

	jobID, err := uuid.Parse(payload.JobID)
	if err != nil {
		return fmt.Errorf("invalid job ID: %w", err)
	}

	log.Printf("[PROTECT] Starting job: %s", payload.JobID)

	// Mark job as started
	if err := taskCtx.JobRepo.MarkStarted(ctx, jobID); err != nil {
		log.Printf("[PROTECT] Failed to mark job as started: %v", err)
	}

	updateProgress(ctx, jobID, 10)

	// Get input file
	fileID, err := uuid.Parse(payload.FileID)
	if err != nil {
		return markJobFailed(ctx, jobID, "invalid file ID")
	}

	file, err := taskCtx.FileRepo.GetByID(ctx, fileID)
	if err != nil || file == nil {
		return markJobFailed(ctx, jobID, "file not found")
	}

	inputPath := taskCtx.Storage.GetFullPath(file.StoragePath)
	updateProgress(ctx, jobID, 20)

	// Create temp output directory
	outputDir, err := os.MkdirTemp("", "protect_")
	if err != nil {
		return markJobFailed(ctx, jobID, "failed to create output directory")
	}
	defer os.RemoveAll(outputDir)

	outputPath := filepath.Join(outputDir, "protected.pdf")

	updateProgress(ctx, jobID, 40)

	// Protect PDF
	protectOpts := pdf.ProtectOptions{
		InputPath:     inputPath,
		OutputPath:    outputPath,
		UserPassword:  payload.UserPassword,
		OwnerPassword: payload.OwnerPassword,
		Permissions:   payload.Permissions,
	}

	if err := taskCtx.PDF.Protect(ctx, protectOpts); err != nil {
		return markJobFailed(ctx, jobID, fmt.Sprintf("protect failed: %v", err))
	}

	updateProgress(ctx, jobID, 70)

	// Save result to storage
	resultFile, err := os.Open(outputPath)
	if err != nil {
		return markJobFailed(ctx, jobID, "failed to open result file")
	}
	defer resultFile.Close()

	// Generate output filename
	originalName := file.OriginalName
	ext := filepath.Ext(originalName)
	baseName := strings.TrimSuffix(originalName, ext)
	outputName := baseName + "_protected.pdf"

	storagePath, err := taskCtx.Storage.SaveProcessed(ctx, resultFile, outputName)
	if err != nil {
		return markJobFailed(ctx, jobID, "failed to save result file")
	}

	// Get file info
	size, _ := taskCtx.Storage.GetSize(storagePath)
	fullPath := taskCtx.Storage.GetFullPath(storagePath)
	pageCount, _ := taskCtx.PDF.GetPageCount(fullPath)

	// Create file record
	fileCreate := &model.FileCreate{
		OriginalName: outputName,
		StoragePath:  storagePath,
		MimeType:     "application/pdf",
		SizeBytes:    size,
		PageCount:    &pageCount,
		ExpiresAt:    time.Now().Add(24 * time.Hour),
	}

	savedFile, err := taskCtx.FileRepo.Create(ctx, fileCreate)
	if err != nil {
		return markJobFailed(ctx, jobID, "failed to create file record")
	}

	updateProgress(ctx, jobID, 100)

	// Mark job as completed
	if err := taskCtx.JobRepo.MarkCompleted(ctx, jobID, savedFile.ID); err != nil {
		log.Printf("[PROTECT] Failed to mark job as completed: %v", err)
		return err
	}

	log.Printf("[PROTECT] Completed job: %s, output: %s", payload.JobID, savedFile.ID)
	return nil
}

// HandleUnlock handles PDF unlock tasks
func HandleUnlock(ctx context.Context, t *asynq.Task) error {
	var payload UnlockPayload
	if err := json.Unmarshal(t.Payload(), &payload); err != nil {
		return fmt.Errorf("failed to unmarshal payload: %w", err)
	}

	jobID, err := uuid.Parse(payload.JobID)
	if err != nil {
		return fmt.Errorf("invalid job ID: %w", err)
	}

	log.Printf("[UNLOCK] Starting job: %s", payload.JobID)

	// Mark job as started
	if err := taskCtx.JobRepo.MarkStarted(ctx, jobID); err != nil {
		log.Printf("[UNLOCK] Failed to mark job as started: %v", err)
	}

	updateProgress(ctx, jobID, 10)

	// Get input file
	fileID, err := uuid.Parse(payload.FileID)
	if err != nil {
		return markJobFailed(ctx, jobID, "invalid file ID")
	}

	file, err := taskCtx.FileRepo.GetByID(ctx, fileID)
	if err != nil || file == nil {
		return markJobFailed(ctx, jobID, "file not found")
	}

	inputPath := taskCtx.Storage.GetFullPath(file.StoragePath)
	updateProgress(ctx, jobID, 20)

	// Create temp output directory
	outputDir, err := os.MkdirTemp("", "unlock_")
	if err != nil {
		return markJobFailed(ctx, jobID, "failed to create output directory")
	}
	defer os.RemoveAll(outputDir)

	outputPath := filepath.Join(outputDir, "unlocked.pdf")

	updateProgress(ctx, jobID, 40)

	// Unlock PDF
	unlockOpts := pdf.UnlockOptions{
		InputPath:  inputPath,
		OutputPath: outputPath,
		Password:   payload.Password,
	}

	if err := taskCtx.PDF.Unlock(ctx, unlockOpts); err != nil {
		return markJobFailed(ctx, jobID, fmt.Sprintf("unlock failed: %v", err))
	}

	updateProgress(ctx, jobID, 70)

	// Save result to storage
	resultFile, err := os.Open(outputPath)
	if err != nil {
		return markJobFailed(ctx, jobID, "failed to open result file")
	}
	defer resultFile.Close()

	// Generate output filename
	originalName := file.OriginalName
	ext := filepath.Ext(originalName)
	baseName := strings.TrimSuffix(originalName, ext)
	outputName := baseName + "_unlocked.pdf"

	storagePath, err := taskCtx.Storage.SaveProcessed(ctx, resultFile, outputName)
	if err != nil {
		return markJobFailed(ctx, jobID, "failed to save result file")
	}

	// Get file info
	size, _ := taskCtx.Storage.GetSize(storagePath)
	fullPath := taskCtx.Storage.GetFullPath(storagePath)
	pageCount, _ := taskCtx.PDF.GetPageCount(fullPath)

	// Create file record
	fileCreate := &model.FileCreate{
		OriginalName: outputName,
		StoragePath:  storagePath,
		MimeType:     "application/pdf",
		SizeBytes:    size,
		PageCount:    &pageCount,
		ExpiresAt:    time.Now().Add(24 * time.Hour),
	}

	savedFile, err := taskCtx.FileRepo.Create(ctx, fileCreate)
	if err != nil {
		return markJobFailed(ctx, jobID, "failed to create file record")
	}

	updateProgress(ctx, jobID, 100)

	// Mark job as completed
	if err := taskCtx.JobRepo.MarkCompleted(ctx, jobID, savedFile.ID); err != nil {
		log.Printf("[UNLOCK] Failed to mark job as completed: %v", err)
		return err
	}

	log.Printf("[UNLOCK] Completed job: %s, output: %s", payload.JobID, savedFile.ID)
	return nil
}

// HandleSign handles PDF signature tasks
func HandleSign(ctx context.Context, t *asynq.Task) error {
	var payload SignPayload
	if err := json.Unmarshal(t.Payload(), &payload); err != nil {
		return fmt.Errorf("failed to unmarshal payload: %w", err)
	}

	jobID, err := uuid.Parse(payload.JobID)
	if err != nil {
		return fmt.Errorf("invalid job ID: %w", err)
	}

	log.Printf("[SIGN] Starting job: %s", payload.JobID)

	// Mark job as started
	if err := taskCtx.JobRepo.MarkStarted(ctx, jobID); err != nil {
		log.Printf("[SIGN] Failed to mark job as started: %v", err)
	}

	updateProgress(ctx, jobID, 10)

	// Get input file
	fileID, err := uuid.Parse(payload.FileID)
	if err != nil {
		return markJobFailed(ctx, jobID, "invalid file ID")
	}

	file, err := taskCtx.FileRepo.GetByID(ctx, fileID)
	if err != nil || file == nil {
		return markJobFailed(ctx, jobID, "file not found")
	}

	inputPath := taskCtx.Storage.GetFullPath(file.StoragePath)
	updateProgress(ctx, jobID, 20)

	// Create temp output directory
	outputDir, err := os.MkdirTemp("", "sign_")
	if err != nil {
		return markJobFailed(ctx, jobID, "failed to create output directory")
	}
	defer os.RemoveAll(outputDir)

	// Handle signature image
	var signatureImagePath string
	if payload.SignatureType == "image" && payload.SignatureFileID != "" {
		sigFileID, err := uuid.Parse(payload.SignatureFileID)
		if err == nil {
			sigFile, _ := taskCtx.FileRepo.GetByID(ctx, sigFileID)
			if sigFile != nil {
				signatureImagePath = taskCtx.Storage.GetFullPath(sigFile.StoragePath)
			}
		}
	} else if payload.SignatureType == "draw" && payload.SignatureData != "" {
		// Decode base64 PNG and save to temp file
		signatureImagePath = filepath.Join(outputDir, "signature.png")
		imgData, err := base64.StdEncoding.DecodeString(payload.SignatureData)
		if err != nil {
			return markJobFailed(ctx, jobID, "invalid signature data")
		}
		if err := os.WriteFile(signatureImagePath, imgData, 0600); err != nil {
			return markJobFailed(ctx, jobID, "failed to save signature image")
		}
	}

	outputPath := filepath.Join(outputDir, "signed.pdf")

	updateProgress(ctx, jobID, 40)

	// Sign PDF
	signOpts := pdf.SignOptions{
		InputPath:          inputPath,
		OutputPath:         outputPath,
		SignatureType:      payload.SignatureType,
		SignatureText:      payload.SignatureText,
		SignatureImagePath: signatureImagePath,
		Page:               payload.Page,
		X:                  payload.X,
		Y:                  payload.Y,
		Width:              payload.Width,
		Height:             payload.Height,
	}

	if err := taskCtx.PDF.Sign(ctx, signOpts); err != nil {
		return markJobFailed(ctx, jobID, fmt.Sprintf("sign failed: %v", err))
	}

	updateProgress(ctx, jobID, 70)

	// Save result to storage
	resultFile, err := os.Open(outputPath)
	if err != nil {
		return markJobFailed(ctx, jobID, "failed to open result file")
	}
	defer resultFile.Close()

	// Generate output filename
	originalName := file.OriginalName
	ext := filepath.Ext(originalName)
	baseName := strings.TrimSuffix(originalName, ext)
	outputName := baseName + "_signed.pdf"

	storagePath, err := taskCtx.Storage.SaveProcessed(ctx, resultFile, outputName)
	if err != nil {
		return markJobFailed(ctx, jobID, "failed to save result file")
	}

	// Get file info
	size, _ := taskCtx.Storage.GetSize(storagePath)
	fullPath := taskCtx.Storage.GetFullPath(storagePath)
	pageCount, _ := taskCtx.PDF.GetPageCount(fullPath)

	// Create file record
	fileCreate := &model.FileCreate{
		OriginalName: outputName,
		StoragePath:  storagePath,
		MimeType:     "application/pdf",
		SizeBytes:    size,
		PageCount:    &pageCount,
		ExpiresAt:    time.Now().Add(24 * time.Hour),
	}

	savedFile, err := taskCtx.FileRepo.Create(ctx, fileCreate)
	if err != nil {
		return markJobFailed(ctx, jobID, "failed to create file record")
	}

	updateProgress(ctx, jobID, 100)

	// Mark job as completed
	if err := taskCtx.JobRepo.MarkCompleted(ctx, jobID, savedFile.ID); err != nil {
		log.Printf("[SIGN] Failed to mark job as completed: %v", err)
		return err
	}

	log.Printf("[SIGN] Completed job: %s, output: %s", payload.JobID, savedFile.ID)
	return nil
}

// HandleRedact handles PDF redaction tasks
func HandleRedact(ctx context.Context, t *asynq.Task) error {
	var payload RedactPayload
	if err := json.Unmarshal(t.Payload(), &payload); err != nil {
		return fmt.Errorf("failed to unmarshal payload: %w", err)
	}

	jobID, err := uuid.Parse(payload.JobID)
	if err != nil {
		return fmt.Errorf("invalid job ID: %w", err)
	}

	log.Printf("[REDACT] Starting job: %s", payload.JobID)

	// Mark job as started
	if err := taskCtx.JobRepo.MarkStarted(ctx, jobID); err != nil {
		log.Printf("[REDACT] Failed to mark job as started: %v", err)
	}

	updateProgress(ctx, jobID, 10)

	// Get input file
	fileID, err := uuid.Parse(payload.FileID)
	if err != nil {
		return markJobFailed(ctx, jobID, "invalid file ID")
	}

	file, err := taskCtx.FileRepo.GetByID(ctx, fileID)
	if err != nil || file == nil {
		return markJobFailed(ctx, jobID, "file not found")
	}

	inputPath := taskCtx.Storage.GetFullPath(file.StoragePath)
	updateProgress(ctx, jobID, 20)

	// Create temp output directory
	outputDir, err := os.MkdirTemp("", "redact_")
	if err != nil {
		return markJobFailed(ctx, jobID, "failed to create output directory")
	}
	defer os.RemoveAll(outputDir)

	// Parse redaction areas
	var areas []pdf.RedactionArea
	if payload.Areas != "" {
		if err := json.Unmarshal([]byte(payload.Areas), &areas); err != nil {
			return markJobFailed(ctx, jobID, "invalid redaction areas")
		}
	}

	outputPath := filepath.Join(outputDir, "redacted.pdf")

	updateProgress(ctx, jobID, 40)

	// Redact PDF
	redactOpts := pdf.RedactOptions{
		InputPath:  inputPath,
		OutputPath: outputPath,
		Areas:      areas,
		SearchText: payload.SearchText,
		Color:      payload.Color,
		RemoveText: payload.RemoveText,
	}

	if err := taskCtx.PDF.Redact(ctx, redactOpts); err != nil {
		return markJobFailed(ctx, jobID, fmt.Sprintf("redact failed: %v", err))
	}

	updateProgress(ctx, jobID, 70)

	// Save result to storage
	resultFile, err := os.Open(outputPath)
	if err != nil {
		return markJobFailed(ctx, jobID, "failed to open result file")
	}
	defer resultFile.Close()

	// Generate output filename
	originalName := file.OriginalName
	ext := filepath.Ext(originalName)
	baseName := strings.TrimSuffix(originalName, ext)
	outputName := baseName + "_redacted.pdf"

	storagePath, err := taskCtx.Storage.SaveProcessed(ctx, resultFile, outputName)
	if err != nil {
		return markJobFailed(ctx, jobID, "failed to save result file")
	}

	// Get file info
	size, _ := taskCtx.Storage.GetSize(storagePath)
	fullPath := taskCtx.Storage.GetFullPath(storagePath)
	pageCount, _ := taskCtx.PDF.GetPageCount(fullPath)

	// Create file record
	fileCreate := &model.FileCreate{
		OriginalName: outputName,
		StoragePath:  storagePath,
		MimeType:     "application/pdf",
		SizeBytes:    size,
		PageCount:    &pageCount,
		ExpiresAt:    time.Now().Add(24 * time.Hour),
	}

	savedFile, err := taskCtx.FileRepo.Create(ctx, fileCreate)
	if err != nil {
		return markJobFailed(ctx, jobID, "failed to create file record")
	}

	updateProgress(ctx, jobID, 100)

	// Mark job as completed
	if err := taskCtx.JobRepo.MarkCompleted(ctx, jobID, savedFile.ID); err != nil {
		log.Printf("[REDACT] Failed to mark job as completed: %v", err)
		return err
	}

	log.Printf("[REDACT] Completed job: %s, output: %s", payload.JobID, savedFile.ID)
	return nil
}
