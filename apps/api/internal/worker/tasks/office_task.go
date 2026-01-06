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

// OfficeToPDFPayload contains data for Office to PDF conversion task
type OfficeToPDFPayload struct {
	JobID      string `json:"job_id"`
	FileID     string `json:"file_id"`
	SourceType string `json:"source_type"` // "word", "excel", "powerpoint"
}

// PDFToOfficePayload contains data for PDF to Office conversion task
type PDFToOfficePayload struct {
	JobID      string `json:"job_id"`
	FileID     string `json:"file_id"`
	TargetType string `json:"target_type"` // "docx", "xlsx", "pptx", "odt", "ods", "odp"
}

// HandleOfficeToPDF handles Office to PDF conversion tasks
func HandleOfficeToPDF(ctx context.Context, t *asynq.Task) error {
	var payload OfficeToPDFPayload
	if err := json.Unmarshal(t.Payload(), &payload); err != nil {
		return fmt.Errorf("failed to unmarshal payload: %w", err)
	}

	jobID, err := uuid.Parse(payload.JobID)
	if err != nil {
		return fmt.Errorf("invalid job ID: %w", err)
	}

	log.Printf("[OFFICE2PDF] Starting job: %s, type: %s", payload.JobID, payload.SourceType)

	// Mark job as started
	if err := taskCtx.JobRepo.MarkStarted(ctx, jobID); err != nil {
		log.Printf("[OFFICE2PDF] Failed to mark job as started: %v", err)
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
	outputDir, err := os.MkdirTemp("", "office2pdf_")
	if err != nil {
		return markJobFailed(ctx, jobID, "failed to create output directory")
	}
	defer os.RemoveAll(outputDir)

	// Perform conversion
	convertOpts := pdf.OfficeToPDFOptions{
		InputPath:  inputPath,
		OutputDir:  outputDir,
		SourceType: payload.SourceType,
	}

	updateProgress(ctx, jobID, 40)

	outputPath, err := taskCtx.PDF.OfficeToPDF(ctx, convertOpts)
	if err != nil {
		return markJobFailed(ctx, jobID, fmt.Sprintf("conversion failed: %v", err))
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
	outputName := baseName + ".pdf"

	storagePath, err := taskCtx.Storage.SaveProcessed(ctx, resultFile, outputName)
	if err != nil {
		return markJobFailed(ctx, jobID, "failed to save result file")
	}

	// Get file size and page count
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
		log.Printf("[OFFICE2PDF] Failed to mark job as completed: %v", err)
		return err
	}

	log.Printf("[OFFICE2PDF] Completed job: %s, output: %s, pages: %d", payload.JobID, savedFile.ID, pageCount)
	return nil
}

// HandlePDFToOffice handles PDF to Office conversion tasks
func HandlePDFToOffice(ctx context.Context, t *asynq.Task) error {
	var payload PDFToOfficePayload
	if err := json.Unmarshal(t.Payload(), &payload); err != nil {
		return fmt.Errorf("failed to unmarshal payload: %w", err)
	}

	jobID, err := uuid.Parse(payload.JobID)
	if err != nil {
		return fmt.Errorf("invalid job ID: %w", err)
	}

	log.Printf("[PDF2OFFICE] Starting job: %s, target: %s", payload.JobID, payload.TargetType)

	// Mark job as started
	if err := taskCtx.JobRepo.MarkStarted(ctx, jobID); err != nil {
		log.Printf("[PDF2OFFICE] Failed to mark job as started: %v", err)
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
	outputDir, err := os.MkdirTemp("", "pdf2office_")
	if err != nil {
		return markJobFailed(ctx, jobID, "failed to create output directory")
	}
	defer os.RemoveAll(outputDir)

	updateProgress(ctx, jobID, 40)

	var outputPath string

	// Use specialized converters for xlsx and pptx, standard for docx/odt
	switch payload.TargetType {
	case "xlsx", "ods":
		// Use image-based Excel conversion
		excelOpts := pdf.PDFToExcelOptions{
			InputPath: inputPath,
			OutputDir: outputDir,
			DPI:       150,
		}
		outputPath, err = taskCtx.PDF.PDFToExcel(ctx, excelOpts)
		if err != nil {
			return markJobFailed(ctx, jobID, fmt.Sprintf("conversion failed: %v", err))
		}

	case "pptx", "odp":
		// Use image-based PowerPoint conversion
		pptxOpts := pdf.PDFToPowerPointOptions{
			InputPath: inputPath,
			OutputDir: outputDir,
			DPI:       150,
		}
		outputPath, err = taskCtx.PDF.PDFToPowerPoint(ctx, pptxOpts)
		if err != nil {
			return markJobFailed(ctx, jobID, fmt.Sprintf("conversion failed: %v", err))
		}

	default:
		// Use LibreOffice for docx/odt (Word)
		convertOpts := pdf.PDFToOfficeOptions{
			InputPath:  inputPath,
			OutputDir:  outputDir,
			TargetType: payload.TargetType,
		}
		outputPath, err = taskCtx.PDF.PDFToOffice(ctx, convertOpts)
		if err != nil {
			return markJobFailed(ctx, jobID, fmt.Sprintf("conversion failed: %v", err))
		}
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
	outputExt := "." + payload.TargetType
	outputName := baseName + outputExt

	storagePath, err := taskCtx.Storage.SaveProcessed(ctx, resultFile, outputName)
	if err != nil {
		return markJobFailed(ctx, jobID, "failed to save result file")
	}

	// Get file size
	size, _ := taskCtx.Storage.GetSize(storagePath)

	// Determine MIME type
	mimeType := getMIMETypeForExtension(payload.TargetType)

	// Create file record
	fileCreate := &model.FileCreate{
		OriginalName: outputName,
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

	// Mark job as completed
	if err := taskCtx.JobRepo.MarkCompleted(ctx, jobID, savedFile.ID); err != nil {
		log.Printf("[PDF2OFFICE] Failed to mark job as completed: %v", err)
		return err
	}

	log.Printf("[PDF2OFFICE] Completed job: %s, output: %s", payload.JobID, savedFile.ID)
	return nil
}

// getMIMETypeForExtension returns the MIME type for a file extension
func getMIMETypeForExtension(ext string) string {
	switch ext {
	case "docx":
		return "application/vnd.openxmlformats-officedocument.wordprocessingml.document"
	case "xlsx":
		return "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
	case "pptx":
		return "application/vnd.openxmlformats-officedocument.presentationml.presentation"
	case "odt":
		return "application/vnd.oasis.opendocument.text"
	case "ods":
		return "application/vnd.oasis.opendocument.spreadsheet"
	case "odp":
		return "application/vnd.oasis.opendocument.presentation"
	default:
		return "application/octet-stream"
	}
}
