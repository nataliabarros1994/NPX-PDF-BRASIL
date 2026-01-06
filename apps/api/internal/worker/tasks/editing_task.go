package tasks

import (
	"context"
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

// WatermarkPayload contains data for watermark task
type WatermarkPayload struct {
	JobID       string `json:"job_id"`
	FileID      string `json:"file_id"`
	Text        string `json:"text"`
	ImageFileID string `json:"image_file_id"`
	Position    string `json:"position"`
	Opacity     int    `json:"opacity"`
	Scale       int    `json:"scale"`
	Rotation    int    `json:"rotation"`
	Pages       string `json:"pages"`
}

// PageNumbersPayload contains data for page numbers task
type PageNumbersPayload struct {
	JobID       string `json:"job_id"`
	FileID      string `json:"file_id"`
	Position    string `json:"position"`
	Format      string `json:"format"`
	StartPage   int    `json:"start_page"`
	StartNumber int    `json:"start_number"`
	FontSize    int    `json:"font_size"`
	Margin      int    `json:"margin"`
}

// OrganizePayload contains data for page organization task
type OrganizePayload struct {
	JobID       string `json:"job_id"`
	FileID      string `json:"file_id"`
	PageOrder   []int  `json:"page_order"`
	DeletePages []int  `json:"delete_pages"`
}

// CropPayload contains data for crop task
type CropPayload struct {
	JobID  string  `json:"job_id"`
	FileID string  `json:"file_id"`
	Mode   string  `json:"mode"`
	Top    float64 `json:"top"`
	Right  float64 `json:"right"`
	Bottom float64 `json:"bottom"`
	Left   float64 `json:"left"`
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	Width  float64 `json:"width"`
	Height float64 `json:"height"`
	Pages  string  `json:"pages"`
}

// HandleWatermark handles watermark tasks
func HandleWatermark(ctx context.Context, t *asynq.Task) error {
	var payload WatermarkPayload
	if err := json.Unmarshal(t.Payload(), &payload); err != nil {
		return fmt.Errorf("failed to unmarshal payload: %w", err)
	}

	jobID, err := uuid.Parse(payload.JobID)
	if err != nil {
		return fmt.Errorf("invalid job ID: %w", err)
	}

	log.Printf("[WATERMARK] Starting job: %s", payload.JobID)

	// Mark job as started
	if err := taskCtx.JobRepo.MarkStarted(ctx, jobID); err != nil {
		log.Printf("[WATERMARK] Failed to mark job as started: %v", err)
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
	outputDir, err := os.MkdirTemp("", "watermark_")
	if err != nil {
		return markJobFailed(ctx, jobID, "failed to create output directory")
	}
	defer os.RemoveAll(outputDir)

	// Get image path if image watermark
	var imagePath string
	if payload.ImageFileID != "" {
		imgID, err := uuid.Parse(payload.ImageFileID)
		if err == nil {
			imgFile, _ := taskCtx.FileRepo.GetByID(ctx, imgID)
			if imgFile != nil {
				imagePath = taskCtx.Storage.GetFullPath(imgFile.StoragePath)
			}
		}
	}

	// Prepare output path
	outputPath := filepath.Join(outputDir, "watermarked.pdf")

	updateProgress(ctx, jobID, 40)

	// Apply watermark
	watermarkOpts := pdf.WatermarkOptions{
		InputPath:  inputPath,
		OutputPath: outputPath,
		Text:       payload.Text,
		ImagePath:  imagePath,
		Position:   payload.Position,
		Opacity:    float64(payload.Opacity) / 100.0,
		Scale:      float64(payload.Scale) / 100.0,
		Rotation:   payload.Rotation,
		Pages:      payload.Pages,
	}

	if err := taskCtx.PDF.Watermark(ctx, watermarkOpts); err != nil {
		return markJobFailed(ctx, jobID, fmt.Sprintf("watermark failed: %v", err))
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
	outputName := baseName + "_watermarked.pdf"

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
		log.Printf("[WATERMARK] Failed to mark job as completed: %v", err)
		return err
	}

	log.Printf("[WATERMARK] Completed job: %s, output: %s", payload.JobID, savedFile.ID)
	return nil
}

// HandlePageNumbers handles page numbering tasks
func HandlePageNumbers(ctx context.Context, t *asynq.Task) error {
	var payload PageNumbersPayload
	if err := json.Unmarshal(t.Payload(), &payload); err != nil {
		return fmt.Errorf("failed to unmarshal payload: %w", err)
	}

	jobID, err := uuid.Parse(payload.JobID)
	if err != nil {
		return fmt.Errorf("invalid job ID: %w", err)
	}

	log.Printf("[PAGENUMBERS] Starting job: %s", payload.JobID)

	// Mark job as started
	if err := taskCtx.JobRepo.MarkStarted(ctx, jobID); err != nil {
		log.Printf("[PAGENUMBERS] Failed to mark job as started: %v", err)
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
	outputDir, err := os.MkdirTemp("", "pagenumbers_")
	if err != nil {
		return markJobFailed(ctx, jobID, "failed to create output directory")
	}
	defer os.RemoveAll(outputDir)

	// Prepare output path
	outputPath := filepath.Join(outputDir, "numbered.pdf")

	updateProgress(ctx, jobID, 40)

	// Add page numbers
	pageNumOpts := pdf.PageNumbersOptions{
		InputPath:   inputPath,
		OutputPath:  outputPath,
		Position:    payload.Position,
		Format:      payload.Format,
		StartPage:   payload.StartPage,
		StartNumber: payload.StartNumber,
		FontSize:    payload.FontSize,
		Margin:      payload.Margin,
	}

	if err := taskCtx.PDF.AddPageNumbers(ctx, pageNumOpts); err != nil {
		return markJobFailed(ctx, jobID, fmt.Sprintf("page numbering failed: %v", err))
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
	outputName := baseName + "_numbered.pdf"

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
		log.Printf("[PAGENUMBERS] Failed to mark job as completed: %v", err)
		return err
	}

	log.Printf("[PAGENUMBERS] Completed job: %s, output: %s", payload.JobID, savedFile.ID)
	return nil
}

// HandleOrganize handles page organization tasks
func HandleOrganize(ctx context.Context, t *asynq.Task) error {
	var payload OrganizePayload
	if err := json.Unmarshal(t.Payload(), &payload); err != nil {
		return fmt.Errorf("failed to unmarshal payload: %w", err)
	}

	jobID, err := uuid.Parse(payload.JobID)
	if err != nil {
		return fmt.Errorf("invalid job ID: %w", err)
	}

	log.Printf("[ORGANIZE] Starting job: %s", payload.JobID)

	// Mark job as started
	if err := taskCtx.JobRepo.MarkStarted(ctx, jobID); err != nil {
		log.Printf("[ORGANIZE] Failed to mark job as started: %v", err)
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
	outputDir, err := os.MkdirTemp("", "organize_")
	if err != nil {
		return markJobFailed(ctx, jobID, "failed to create output directory")
	}
	defer os.RemoveAll(outputDir)

	// Prepare output path
	outputPath := filepath.Join(outputDir, "organized.pdf")

	updateProgress(ctx, jobID, 40)

	// Organize pages
	organizeOpts := pdf.OrganizeOptions{
		InputPath:   inputPath,
		OutputPath:  outputPath,
		PageOrder:   payload.PageOrder,
		DeletePages: payload.DeletePages,
	}

	if err := taskCtx.PDF.OrganizePages(ctx, organizeOpts); err != nil {
		return markJobFailed(ctx, jobID, fmt.Sprintf("organize failed: %v", err))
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
	outputName := baseName + "_organized.pdf"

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
		log.Printf("[ORGANIZE] Failed to mark job as completed: %v", err)
		return err
	}

	log.Printf("[ORGANIZE] Completed job: %s, output: %s", payload.JobID, savedFile.ID)
	return nil
}

// HandleCrop handles PDF cropping tasks
func HandleCrop(ctx context.Context, t *asynq.Task) error {
	var payload CropPayload
	if err := json.Unmarshal(t.Payload(), &payload); err != nil {
		return fmt.Errorf("failed to unmarshal payload: %w", err)
	}

	jobID, err := uuid.Parse(payload.JobID)
	if err != nil {
		return fmt.Errorf("invalid job ID: %w", err)
	}

	log.Printf("[CROP] Starting job: %s", payload.JobID)

	// Mark job as started
	if err := taskCtx.JobRepo.MarkStarted(ctx, jobID); err != nil {
		log.Printf("[CROP] Failed to mark job as started: %v", err)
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
	outputDir, err := os.MkdirTemp("", "crop_")
	if err != nil {
		return markJobFailed(ctx, jobID, "failed to create output directory")
	}
	defer os.RemoveAll(outputDir)

	// Prepare output path
	outputPath := filepath.Join(outputDir, "cropped.pdf")

	updateProgress(ctx, jobID, 40)

	// Crop PDF
	cropOpts := pdf.CropOptions{
		InputPath:  inputPath,
		OutputPath: outputPath,
		Mode:       payload.Mode,
		Top:        payload.Top,
		Right:      payload.Right,
		Bottom:     payload.Bottom,
		Left:       payload.Left,
		X:          payload.X,
		Y:          payload.Y,
		Width:      payload.Width,
		Height:     payload.Height,
		Pages:      payload.Pages,
	}

	if err := taskCtx.PDF.Crop(ctx, cropOpts); err != nil {
		return markJobFailed(ctx, jobID, fmt.Sprintf("crop failed: %v", err))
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
	outputName := baseName + "_cropped.pdf"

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
		log.Printf("[CROP] Failed to mark job as completed: %v", err)
		return err
	}

	log.Printf("[CROP] Completed job: %s, output: %s", payload.JobID, savedFile.ID)
	return nil
}
