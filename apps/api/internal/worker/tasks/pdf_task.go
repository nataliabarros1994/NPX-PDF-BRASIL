package tasks

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/google/uuid"
	"github.com/hibiken/asynq"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/pdfbrasil/api/internal/config"
	"github.com/pdfbrasil/api/internal/model"
	"github.com/pdfbrasil/api/internal/repository/postgres"
	"github.com/pdfbrasil/api/internal/service/pdf"
	"github.com/pdfbrasil/api/internal/storage"
)

// TaskContext holds dependencies for task handlers
type TaskContext struct {
	DB       *pgxpool.Pool
	Storage  *storage.LocalStorage
	PDF      *pdf.Service
	JobRepo  *postgres.JobRepository
	FileRepo *postgres.FileRepository
	Config   *config.Config
}

var taskCtx *TaskContext

// InitTaskContext initializes the task context with dependencies
func InitTaskContext(cfg *config.Config, db *pgxpool.Pool, store *storage.LocalStorage) {
	pdfService := pdf.NewService(store)
	taskCtx = &TaskContext{
		DB:       db,
		Storage:  store,
		PDF:      pdfService,
		JobRepo:  postgres.NewJobRepository(db),
		FileRepo: postgres.NewFileRepository(db),
		Config:   cfg,
	}
}

// MergePayload contains data for PDF merge task
type MergePayload struct {
	JobID   string   `json:"job_id"`
	FileIDs []string `json:"file_ids"`
	Order   []int    `json:"order,omitempty"`
}

// SplitPayload contains data for PDF split task
type SplitPayload struct {
	JobID  string `json:"job_id"`
	FileID string `json:"file_id"`
	Pages  string `json:"pages"`
	Mode   string `json:"mode"`
}

// CompressPayload contains data for PDF compress task
type CompressPayload struct {
	JobID  string `json:"job_id"`
	FileID string `json:"file_id"`
	Level  string `json:"level"`
}

// RotatePayload contains data for PDF rotate task
type RotatePayload struct {
	JobID  string `json:"job_id"`
	FileID string `json:"file_id"`
	Angle  int    `json:"angle"`
	Pages  string `json:"pages"`
}

// ToImagePayload contains data for PDF to image conversion task
type ToImagePayload struct {
	JobID  string `json:"job_id"`
	FileID string `json:"file_id"`
	Format string `json:"format"`
	DPI    int    `json:"dpi"`
}

// ImageToPDFPayload contains data for image to PDF conversion task
type ImageToPDFPayload struct {
	JobID    string   `json:"job_id"`
	FileIDs  []string `json:"file_ids"`
	PageSize string   `json:"page_size"`
}

// HandlePDFMerge handles the PDF merge task
func HandlePDFMerge(ctx context.Context, t *asynq.Task) error {
	var payload MergePayload
	if err := json.Unmarshal(t.Payload(), &payload); err != nil {
		return fmt.Errorf("failed to unmarshal payload: %w", err)
	}

	jobID, err := uuid.Parse(payload.JobID)
	if err != nil {
		return fmt.Errorf("invalid job ID: %w", err)
	}

	log.Printf("[MERGE] Starting job: %s with %d files", payload.JobID, len(payload.FileIDs))

	// Mark job as started (processing)
	if err := taskCtx.JobRepo.MarkStarted(ctx, jobID); err != nil {
		log.Printf("[MERGE] Failed to mark job as started: %v", err)
	}

	// Update progress
	updateProgress(ctx, jobID, 10)

	// Get all input files
	var inputPaths []string
	for i, fileIDStr := range payload.FileIDs {
		fileID, err := uuid.Parse(fileIDStr)
		if err != nil {
			return markJobFailed(ctx, jobID, fmt.Sprintf("invalid file ID: %s", fileIDStr))
		}

		file, err := taskCtx.FileRepo.GetByID(ctx, fileID)
		if err != nil || file == nil {
			return markJobFailed(ctx, jobID, fmt.Sprintf("file not found: %s", fileIDStr))
		}

		fullPath := taskCtx.Storage.GetFullPath(file.StoragePath)
		inputPaths = append(inputPaths, fullPath)

		// Update progress based on file loading
		progress := 10 + (i+1)*20/len(payload.FileIDs)
		updateProgress(ctx, jobID, progress)
	}

	// Reorder if specified
	if len(payload.Order) > 0 && len(payload.Order) == len(inputPaths) {
		reordered := make([]string, len(inputPaths))
		for i, idx := range payload.Order {
			if idx >= 0 && idx < len(inputPaths) {
				reordered[i] = inputPaths[idx]
			}
		}
		inputPaths = reordered
	}

	updateProgress(ctx, jobID, 40)

	// Create temp output file
	outputPath, outputFile, err := taskCtx.Storage.CreateTempFile("merged_", ".pdf")
	if err != nil {
		return markJobFailed(ctx, jobID, "failed to create output file")
	}
	if err := outputFile.Close(); err != nil {
		log.Printf("Warning: failed to close temp file: %v", err)
	}

	// Perform merge
	mergeOpts := pdf.MergeOptions{
		InputPaths: inputPaths,
		OutputPath: outputPath,
	}

	if err := taskCtx.PDF.Merge(ctx, mergeOpts); err != nil {
		if removeErr := os.Remove(outputPath); removeErr != nil {
			log.Printf("Warning: failed to cleanup file: %v", removeErr)
		}
		return markJobFailed(ctx, jobID, fmt.Sprintf("merge failed: %v", err))
	}

	updateProgress(ctx, jobID, 80)

	// Save result to storage
	// #nosec G304 - outputPath is generated internally by CreateTempFile, not user input
	resultFile, err := os.Open(outputPath)
	if err != nil {
		return markJobFailed(ctx, jobID, "failed to open result file")
	}
	defer resultFile.Close()
	defer os.Remove(outputPath) // Clean up temp file

	storagePath, err := taskCtx.Storage.SaveProcessed(ctx, resultFile, "merged.pdf")
	if err != nil {
		return markJobFailed(ctx, jobID, "failed to save result file")
	}

	// Get file size
	size, _ := taskCtx.Storage.GetSize(storagePath)

	// Create file record
	fileCreate := &model.FileCreate{
		OriginalName: "merged.pdf",
		StoragePath:  storagePath,
		MimeType:     "application/pdf",
		SizeBytes:    size,
		ExpiresAt:    time.Now().Add(24 * time.Hour),
	}

	savedFile, err := taskCtx.FileRepo.Create(ctx, fileCreate)
	if err != nil {
		return markJobFailed(ctx, jobID, "failed to create file record")
	}

	updateProgress(ctx, jobID, 100)

	// Mark job as completed
	if err := taskCtx.JobRepo.MarkCompleted(ctx, jobID, savedFile.ID); err != nil {
		log.Printf("[MERGE] Failed to mark job as completed: %v", err)
		return err
	}

	log.Printf("[MERGE] Completed job: %s, output: %s", payload.JobID, savedFile.ID)
	return nil
}

// HandlePDFSplit handles the PDF split task
func HandlePDFSplit(ctx context.Context, t *asynq.Task) error {
	var payload SplitPayload
	if err := json.Unmarshal(t.Payload(), &payload); err != nil {
		return fmt.Errorf("failed to unmarshal payload: %w", err)
	}

	jobID, err := uuid.Parse(payload.JobID)
	if err != nil {
		return fmt.Errorf("invalid job ID: %w", err)
	}

	log.Printf("[SPLIT] Starting job: %s", payload.JobID)

	if err := taskCtx.JobRepo.MarkStarted(ctx, jobID); err != nil {
		log.Printf("[SPLIT] Failed to mark job as processing: %v", err)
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
	outputDir, err := os.MkdirTemp("", "split_")
	if err != nil {
		return markJobFailed(ctx, jobID, "failed to create output directory")
	}
	defer os.RemoveAll(outputDir)

	// Perform split
	splitOpts := pdf.SplitOptions{
		InputPath: inputPath,
		OutputDir: outputDir,
		Mode:      payload.Mode,
		Pages:     payload.Pages,
	}

	outputFiles, err := taskCtx.PDF.Split(ctx, splitOpts)
	if err != nil {
		return markJobFailed(ctx, jobID, fmt.Sprintf("split failed: %v", err))
	}

	updateProgress(ctx, jobID, 70)

	// For split, we create a ZIP file containing all parts
	// For now, just use the first file as output (simplified)
	if len(outputFiles) == 0 {
		return markJobFailed(ctx, jobID, "no output files generated")
	}

	// Save first result (in production, would ZIP all files)
	resultFile, err := os.Open(outputFiles[0])
	if err != nil {
		return markJobFailed(ctx, jobID, "failed to open result file")
	}
	defer resultFile.Close()

	storagePath, err := taskCtx.Storage.SaveProcessed(ctx, resultFile, "split_part1.pdf")
	if err != nil {
		return markJobFailed(ctx, jobID, "failed to save result file")
	}

	size, _ := taskCtx.Storage.GetSize(storagePath)

	fileCreate := &model.FileCreate{
		OriginalName: "split_result.pdf",
		StoragePath:  storagePath,
		MimeType:     "application/pdf",
		SizeBytes:    size,
		ExpiresAt:    time.Now().Add(24 * time.Hour),
	}

	savedFile, err := taskCtx.FileRepo.Create(ctx, fileCreate)
	if err != nil {
		return markJobFailed(ctx, jobID, "failed to create file record")
	}

	updateProgress(ctx, jobID, 100)

	if err := taskCtx.JobRepo.MarkCompleted(ctx, jobID, savedFile.ID); err != nil {
		return err
	}

	log.Printf("[SPLIT] Completed job: %s", payload.JobID)
	return nil
}

// HandlePDFCompress handles the PDF compress task
func HandlePDFCompress(ctx context.Context, t *asynq.Task) error {
	var payload CompressPayload
	if err := json.Unmarshal(t.Payload(), &payload); err != nil {
		return fmt.Errorf("failed to unmarshal payload: %w", err)
	}

	jobID, err := uuid.Parse(payload.JobID)
	if err != nil {
		return fmt.Errorf("invalid job ID: %w", err)
	}

	log.Printf("[COMPRESS] Starting job: %s with level: %s", payload.JobID, payload.Level)

	if err := taskCtx.JobRepo.MarkStarted(ctx, jobID); err != nil {
		log.Printf("[COMPRESS] Failed to mark job as processing: %v", err)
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

	// Create temp output file
	outputPath, outputFile, err := taskCtx.Storage.CreateTempFile("compressed_", ".pdf")
	if err != nil {
		return markJobFailed(ctx, jobID, "failed to create output file")
	}
	if err := outputFile.Close(); err != nil {
		log.Printf("Warning: failed to close temp file: %v", err)
	}

	// Perform compression
	compressOpts := pdf.CompressOptions{
		InputPath:  inputPath,
		OutputPath: outputPath,
		Level:      payload.Level,
	}

	if err := taskCtx.PDF.Compress(ctx, compressOpts); err != nil {
		if removeErr := os.Remove(outputPath); removeErr != nil {
			log.Printf("Warning: failed to cleanup file: %v", removeErr)
		}
		return markJobFailed(ctx, jobID, fmt.Sprintf("compression failed: %v", err))
	}

	updateProgress(ctx, jobID, 80)

	// Save result
	// #nosec G304 - outputPath is generated internally by CreateTempFile, not user input
	resultFile, err := os.Open(outputPath)
	if err != nil {
		return markJobFailed(ctx, jobID, "failed to open result file")
	}
	defer resultFile.Close()
	defer os.Remove(outputPath)

	storagePath, err := taskCtx.Storage.SaveProcessed(ctx, resultFile, "compressed.pdf")
	if err != nil {
		return markJobFailed(ctx, jobID, "failed to save result file")
	}

	size, _ := taskCtx.Storage.GetSize(storagePath)

	fileCreate := &model.FileCreate{
		OriginalName: "compressed_" + file.OriginalName,
		StoragePath:  storagePath,
		MimeType:     "application/pdf",
		SizeBytes:    size,
		ExpiresAt:    time.Now().Add(24 * time.Hour),
	}

	savedFile, err := taskCtx.FileRepo.Create(ctx, fileCreate)
	if err != nil {
		return markJobFailed(ctx, jobID, "failed to create file record")
	}

	updateProgress(ctx, jobID, 100)

	if err := taskCtx.JobRepo.MarkCompleted(ctx, jobID, savedFile.ID); err != nil {
		return err
	}

	log.Printf("[COMPRESS] Completed job: %s, original: %d bytes, compressed: %d bytes",
		payload.JobID, file.SizeBytes, size)
	return nil
}

// HandlePDFRotate handles the PDF rotate task
func HandlePDFRotate(ctx context.Context, t *asynq.Task) error {
	var payload RotatePayload
	if err := json.Unmarshal(t.Payload(), &payload); err != nil {
		return fmt.Errorf("failed to unmarshal payload: %w", err)
	}

	jobID, err := uuid.Parse(payload.JobID)
	if err != nil {
		return fmt.Errorf("invalid job ID: %w", err)
	}

	log.Printf("[ROTATE] Starting job: %s, angle: %d", payload.JobID, payload.Angle)

	if err := taskCtx.JobRepo.MarkStarted(ctx, jobID); err != nil {
		log.Printf("[ROTATE] Failed to mark job as processing: %v", err)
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

	// Create temp output file
	outputPath, outputFile, err := taskCtx.Storage.CreateTempFile("rotated_", ".pdf")
	if err != nil {
		return markJobFailed(ctx, jobID, "failed to create output file")
	}
	if err := outputFile.Close(); err != nil {
		log.Printf("Warning: failed to close temp file: %v", err)
	}

	// Perform rotation
	rotateOpts := pdf.RotateOptions{
		InputPath:  inputPath,
		OutputPath: outputPath,
		Angle:      payload.Angle,
		Pages:      payload.Pages,
	}

	if err := taskCtx.PDF.Rotate(ctx, rotateOpts); err != nil {
		if removeErr := os.Remove(outputPath); removeErr != nil {
			log.Printf("Warning: failed to cleanup file: %v", removeErr)
		}
		return markJobFailed(ctx, jobID, fmt.Sprintf("rotation failed: %v", err))
	}

	updateProgress(ctx, jobID, 80)

	// Save result
	// #nosec G304 - outputPath is generated internally by CreateTempFile, not user input
	resultFile, err := os.Open(outputPath)
	if err != nil {
		return markJobFailed(ctx, jobID, "failed to open result file")
	}
	defer resultFile.Close()
	defer os.Remove(outputPath)

	storagePath, err := taskCtx.Storage.SaveProcessed(ctx, resultFile, "rotated.pdf")
	if err != nil {
		return markJobFailed(ctx, jobID, "failed to save result file")
	}

	size, _ := taskCtx.Storage.GetSize(storagePath)

	fileCreate := &model.FileCreate{
		OriginalName: "rotated_" + file.OriginalName,
		StoragePath:  storagePath,
		MimeType:     "application/pdf",
		SizeBytes:    size,
		ExpiresAt:    time.Now().Add(24 * time.Hour),
	}

	savedFile, err := taskCtx.FileRepo.Create(ctx, fileCreate)
	if err != nil {
		return markJobFailed(ctx, jobID, "failed to create file record")
	}

	updateProgress(ctx, jobID, 100)

	if err := taskCtx.JobRepo.MarkCompleted(ctx, jobID, savedFile.ID); err != nil {
		return err
	}

	log.Printf("[ROTATE] Completed job: %s", payload.JobID)
	return nil
}

// HandlePDFToImage handles the PDF to image conversion task
func HandlePDFToImage(ctx context.Context, t *asynq.Task) error {
	var payload ToImagePayload
	if err := json.Unmarshal(t.Payload(), &payload); err != nil {
		return fmt.Errorf("failed to unmarshal payload: %w", err)
	}

	jobID, err := uuid.Parse(payload.JobID)
	if err != nil {
		return fmt.Errorf("invalid job ID: %w", err)
	}

	log.Printf("[PDF2IMG] Starting job: %s, format: %s", payload.JobID, payload.Format)

	if err := taskCtx.JobRepo.MarkStarted(ctx, jobID); err != nil {
		log.Printf("[PDF2IMG] Failed to mark job as processing: %v", err)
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
	outputDir, err := os.MkdirTemp("", "pdf2img_")
	if err != nil {
		return markJobFailed(ctx, jobID, "failed to create output directory")
	}
	defer os.RemoveAll(outputDir)

	// Perform conversion
	convertOpts := pdf.PDFToImageOptions{
		InputPath: inputPath,
		OutputDir: outputDir,
		Format:    payload.Format,
		DPI:       payload.DPI,
	}

	outputFiles, err := taskCtx.PDF.PDFToImage(ctx, convertOpts)
	if err != nil {
		return markJobFailed(ctx, jobID, fmt.Sprintf("conversion failed: %v", err))
	}

	updateProgress(ctx, jobID, 70)

	if len(outputFiles) == 0 {
		return markJobFailed(ctx, jobID, "no output files generated")
	}

	// Save first image as result (in production, would ZIP all images)
	resultFile, err := os.Open(outputFiles[0])
	if err != nil {
		return markJobFailed(ctx, jobID, "failed to open result file")
	}
	defer resultFile.Close()

	ext := filepath.Ext(outputFiles[0])
	mimeType := "image/jpeg"
	if ext == ".png" {
		mimeType = "image/png"
	}

	storagePath, err := taskCtx.Storage.SaveProcessed(ctx, resultFile, "page_1"+ext)
	if err != nil {
		return markJobFailed(ctx, jobID, "failed to save result file")
	}

	size, _ := taskCtx.Storage.GetSize(storagePath)

	fileCreate := &model.FileCreate{
		OriginalName: "converted_page_1" + ext,
		StoragePath:  storagePath,
		MimeType:     mimeType,
		SizeBytes:    size,
		ExpiresAt:    time.Now().Add(24 * time.Hour),
	}

	savedFile, err := taskCtx.FileRepo.Create(ctx, fileCreate)
	if err != nil {
		return markJobFailed(ctx, jobID, "failed to create file record")
	}

	updateProgress(ctx, jobID, 100)

	if err := taskCtx.JobRepo.MarkCompleted(ctx, jobID, savedFile.ID); err != nil {
		return err
	}

	log.Printf("[PDF2IMG] Completed job: %s, generated %d images", payload.JobID, len(outputFiles))
	return nil
}

// HandleImageToPDF handles the image to PDF conversion task
func HandleImageToPDF(ctx context.Context, t *asynq.Task) error {
	var payload ImageToPDFPayload
	if err := json.Unmarshal(t.Payload(), &payload); err != nil {
		return fmt.Errorf("failed to unmarshal payload: %w", err)
	}

	jobID, err := uuid.Parse(payload.JobID)
	if err != nil {
		return fmt.Errorf("invalid job ID: %w", err)
	}

	log.Printf("[IMG2PDF] Starting job: %s with %d images", payload.JobID, len(payload.FileIDs))

	if err := taskCtx.JobRepo.MarkStarted(ctx, jobID); err != nil {
		log.Printf("[IMG2PDF] Failed to mark job as processing: %v", err)
	}

	updateProgress(ctx, jobID, 10)

	// Get all input files
	var inputPaths []string
	for _, fileIDStr := range payload.FileIDs {
		fileID, err := uuid.Parse(fileIDStr)
		if err != nil {
			return markJobFailed(ctx, jobID, fmt.Sprintf("invalid file ID: %s", fileIDStr))
		}

		file, err := taskCtx.FileRepo.GetByID(ctx, fileID)
		if err != nil || file == nil {
			return markJobFailed(ctx, jobID, fmt.Sprintf("file not found: %s", fileIDStr))
		}

		inputPaths = append(inputPaths, taskCtx.Storage.GetFullPath(file.StoragePath))
	}

	updateProgress(ctx, jobID, 30)

	// Create temp output file path
	outputPath, outputFile, err := taskCtx.Storage.CreateTempFile("images_", ".pdf")
	if err != nil {
		return markJobFailed(ctx, jobID, "failed to create output file")
	}
	if err := outputFile.Close(); err != nil {
		log.Printf("Warning: failed to close temp file: %v", err)
	}
	// Remove the empty temp file - pdfcpu's ImportImagesFile creates the output file itself
	if err := os.Remove(outputPath); err != nil {
		log.Printf("Warning: failed to remove empty temp file: %v", err)
	}

	// Perform conversion
	convertOpts := pdf.ImageToPDFOptions{
		InputPaths: inputPaths,
		OutputPath: outputPath,
		PageSize:   payload.PageSize,
	}

	if err := taskCtx.PDF.ImageToPDF(ctx, convertOpts); err != nil {
		if removeErr := os.Remove(outputPath); removeErr != nil {
			log.Printf("Warning: failed to cleanup file: %v", removeErr)
		}
		return markJobFailed(ctx, jobID, fmt.Sprintf("conversion failed: %v", err))
	}

	updateProgress(ctx, jobID, 80)

	// Save result
	// #nosec G304 - outputPath is generated internally by CreateTempFile, not user input
	resultFile, err := os.Open(outputPath)
	if err != nil {
		return markJobFailed(ctx, jobID, "failed to open result file")
	}
	defer resultFile.Close()
	defer os.Remove(outputPath)

	storagePath, err := taskCtx.Storage.SaveProcessed(ctx, resultFile, "images.pdf")
	if err != nil {
		return markJobFailed(ctx, jobID, "failed to save result file")
	}

	size, _ := taskCtx.Storage.GetSize(storagePath)

	fileCreate := &model.FileCreate{
		OriginalName: "images.pdf",
		StoragePath:  storagePath,
		MimeType:     "application/pdf",
		SizeBytes:    size,
		ExpiresAt:    time.Now().Add(24 * time.Hour),
	}

	savedFile, err := taskCtx.FileRepo.Create(ctx, fileCreate)
	if err != nil {
		return markJobFailed(ctx, jobID, "failed to create file record")
	}

	updateProgress(ctx, jobID, 100)

	if err := taskCtx.JobRepo.MarkCompleted(ctx, jobID, savedFile.ID); err != nil {
		return err
	}

	log.Printf("[IMG2PDF] Completed job: %s", payload.JobID)
	return nil
}

// Helper functions

func updateProgress(ctx context.Context, jobID uuid.UUID, progress int) {
	if err := taskCtx.JobRepo.UpdateProgress(ctx, jobID, progress); err != nil {
		log.Printf("Failed to update progress for job %s: %v", jobID, err)
	}
}

func markJobFailed(ctx context.Context, jobID uuid.UUID, message string) error {
	log.Printf("Job %s failed: %s", jobID, message)
	if err := taskCtx.JobRepo.MarkFailed(ctx, jobID, message); err != nil {
		log.Printf("Failed to mark job as failed: %v", err)
	}
	return fmt.Errorf("%s", message)
}

// CreateMergeTask creates a new PDF merge task
func CreateMergeTask(jobID string, fileIDs []string, order []int) (*asynq.Task, error) {
	payload := MergePayload{
		JobID:   jobID,
		FileIDs: fileIDs,
		Order:   order,
	}

	data, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	return asynq.NewTask("pdf:merge", data), nil
}

// CreateSplitTask creates a new PDF split task
func CreateSplitTask(jobID, fileID, pages, mode string) (*asynq.Task, error) {
	payload := SplitPayload{
		JobID:  jobID,
		FileID: fileID,
		Pages:  pages,
		Mode:   mode,
	}

	data, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	return asynq.NewTask("pdf:split", data), nil
}

// CreateCompressTask creates a new PDF compress task
func CreateCompressTask(jobID, fileID, level string) (*asynq.Task, error) {
	payload := CompressPayload{
		JobID:  jobID,
		FileID: fileID,
		Level:  level,
	}

	data, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	return asynq.NewTask("pdf:compress", data), nil
}

// CreateRotateTask creates a new PDF rotate task
func CreateRotateTask(jobID, fileID string, angle int, pages string) (*asynq.Task, error) {
	payload := RotatePayload{
		JobID:  jobID,
		FileID: fileID,
		Angle:  angle,
		Pages:  pages,
	}

	data, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	return asynq.NewTask("pdf:rotate", data), nil
}

// Placeholder to avoid unused import error
var _ = bytes.Buffer{}
