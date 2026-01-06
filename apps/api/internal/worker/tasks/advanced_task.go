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

// OCRPayload contains data for OCR task
type OCRPayload struct {
	JobID    string `json:"job_id"`
	FileID   string `json:"file_id"`
	Language string `json:"language"`
	Pages    string `json:"pages"`
	Deskew   bool   `json:"deskew"`
	Enhance  bool   `json:"enhance"`
}

// PDFAPayload contains data for PDF/A conversion task
type PDFAPayload struct {
	JobID        string `json:"job_id"`
	FileID       string `json:"file_id"`
	ConformLevel string `json:"conform_level"`
}

// RepairPayload contains data for repair task
type RepairPayload struct {
	JobID  string `json:"job_id"`
	FileID string `json:"file_id"`
}

// ComparePayload contains data for compare task
type ComparePayload struct {
	JobID      string `json:"job_id"`
	FileID1    string `json:"file_id_1"`
	FileID2    string `json:"file_id_2"`
	OutputMode string `json:"output_mode"`
}

// HTMLToPDFPayload contains data for HTML to PDF task
type HTMLToPDFPayload struct {
	JobID           string  `json:"job_id"`
	URL             string  `json:"url"`
	HTML            string  `json:"html"`
	PageSize        string  `json:"page_size"`
	Orientation     string  `json:"orientation"`
	MarginTop       int     `json:"margin_top"`
	MarginBottom    int     `json:"margin_bottom"`
	MarginLeft      int     `json:"margin_left"`
	MarginRight     int     `json:"margin_right"`
	PrintBackground bool    `json:"print_background"`
	Scale           float64 `json:"scale"`
}

// HandleOCR handles PDF OCR tasks using Tesseract
func HandleOCR(ctx context.Context, t *asynq.Task) error {
	var payload OCRPayload
	if err := json.Unmarshal(t.Payload(), &payload); err != nil {
		return fmt.Errorf("failed to unmarshal payload: %w", err)
	}

	jobID, err := uuid.Parse(payload.JobID)
	if err != nil {
		return fmt.Errorf("invalid job ID: %w", err)
	}

	log.Printf("[OCR] Starting job: %s", payload.JobID)

	// Mark job as started
	if err := taskCtx.JobRepo.MarkStarted(ctx, jobID); err != nil {
		log.Printf("[OCR] Failed to mark job as started: %v", err)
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
	outputDir, err := os.MkdirTemp("", "ocr_")
	if err != nil {
		return markJobFailed(ctx, jobID, "failed to create output directory")
	}
	defer os.RemoveAll(outputDir)

	outputPath := filepath.Join(outputDir, "ocr_output.pdf")

	updateProgress(ctx, jobID, 40)

	// Run OCR
	ocrOpts := pdf.OCROptions{
		InputPath:  inputPath,
		OutputPath: outputPath,
		Language:   payload.Language,
		Pages:      payload.Pages,
		Deskew:     payload.Deskew,
		Enhance:    payload.Enhance,
	}

	if err := taskCtx.PDF.OCR(ctx, ocrOpts); err != nil {
		return markJobFailed(ctx, jobID, fmt.Sprintf("OCR failed: %v", err))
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
	outputName := baseName + "_ocr.pdf"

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
		log.Printf("[OCR] Failed to mark job as completed: %v", err)
		return err
	}

	log.Printf("[OCR] Completed job: %s, output: %s", payload.JobID, savedFile.ID)
	return nil
}

// HandlePDFA handles PDF/A conversion tasks
func HandlePDFA(ctx context.Context, t *asynq.Task) error {
	var payload PDFAPayload
	if err := json.Unmarshal(t.Payload(), &payload); err != nil {
		return fmt.Errorf("failed to unmarshal payload: %w", err)
	}

	jobID, err := uuid.Parse(payload.JobID)
	if err != nil {
		return fmt.Errorf("invalid job ID: %w", err)
	}

	log.Printf("[PDFA] Starting job: %s", payload.JobID)

	// Mark job as started
	if err := taskCtx.JobRepo.MarkStarted(ctx, jobID); err != nil {
		log.Printf("[PDFA] Failed to mark job as started: %v", err)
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
	outputDir, err := os.MkdirTemp("", "pdfa_")
	if err != nil {
		return markJobFailed(ctx, jobID, "failed to create output directory")
	}
	defer os.RemoveAll(outputDir)

	outputPath := filepath.Join(outputDir, "pdfa_output.pdf")

	updateProgress(ctx, jobID, 40)

	// Convert to PDF/A
	pdfaOpts := pdf.PDFAOptions{
		InputPath:    inputPath,
		OutputPath:   outputPath,
		ConformLevel: payload.ConformLevel,
	}

	if err := taskCtx.PDF.ConvertToPDFA(ctx, pdfaOpts); err != nil {
		return markJobFailed(ctx, jobID, fmt.Sprintf("PDF/A conversion failed: %v", err))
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
	outputName := baseName + "_pdfa.pdf"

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
		log.Printf("[PDFA] Failed to mark job as completed: %v", err)
		return err
	}

	log.Printf("[PDFA] Completed job: %s, output: %s", payload.JobID, savedFile.ID)
	return nil
}

// HandleRepair handles PDF repair tasks
func HandleRepair(ctx context.Context, t *asynq.Task) error {
	var payload RepairPayload
	if err := json.Unmarshal(t.Payload(), &payload); err != nil {
		return fmt.Errorf("failed to unmarshal payload: %w", err)
	}

	jobID, err := uuid.Parse(payload.JobID)
	if err != nil {
		return fmt.Errorf("invalid job ID: %w", err)
	}

	log.Printf("[REPAIR] Starting job: %s", payload.JobID)

	// Mark job as started
	if err := taskCtx.JobRepo.MarkStarted(ctx, jobID); err != nil {
		log.Printf("[REPAIR] Failed to mark job as started: %v", err)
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
	outputDir, err := os.MkdirTemp("", "repair_")
	if err != nil {
		return markJobFailed(ctx, jobID, "failed to create output directory")
	}
	defer os.RemoveAll(outputDir)

	outputPath := filepath.Join(outputDir, "repaired.pdf")

	updateProgress(ctx, jobID, 40)

	// Repair PDF
	repairOpts := pdf.RepairOptions{
		InputPath:  inputPath,
		OutputPath: outputPath,
	}

	if err := taskCtx.PDF.Repair(ctx, repairOpts); err != nil {
		return markJobFailed(ctx, jobID, fmt.Sprintf("repair failed: %v", err))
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
	outputName := baseName + "_repaired.pdf"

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
		log.Printf("[REPAIR] Failed to mark job as completed: %v", err)
		return err
	}

	log.Printf("[REPAIR] Completed job: %s, output: %s", payload.JobID, savedFile.ID)
	return nil
}

// HandleCompare handles PDF comparison tasks
func HandleCompare(ctx context.Context, t *asynq.Task) error {
	var payload ComparePayload
	if err := json.Unmarshal(t.Payload(), &payload); err != nil {
		return fmt.Errorf("failed to unmarshal payload: %w", err)
	}

	jobID, err := uuid.Parse(payload.JobID)
	if err != nil {
		return fmt.Errorf("invalid job ID: %w", err)
	}

	log.Printf("[COMPARE] Starting job: %s", payload.JobID)

	// Mark job as started
	if err := taskCtx.JobRepo.MarkStarted(ctx, jobID); err != nil {
		log.Printf("[COMPARE] Failed to mark job as started: %v", err)
	}

	updateProgress(ctx, jobID, 10)

	// Get first file
	fileID1, err := uuid.Parse(payload.FileID1)
	if err != nil {
		return markJobFailed(ctx, jobID, "invalid file ID 1")
	}

	file1, err := taskCtx.FileRepo.GetByID(ctx, fileID1)
	if err != nil || file1 == nil {
		return markJobFailed(ctx, jobID, "file 1 not found")
	}

	// Get second file
	fileID2, err := uuid.Parse(payload.FileID2)
	if err != nil {
		return markJobFailed(ctx, jobID, "invalid file ID 2")
	}

	file2, err := taskCtx.FileRepo.GetByID(ctx, fileID2)
	if err != nil || file2 == nil {
		return markJobFailed(ctx, jobID, "file 2 not found")
	}

	inputPath1 := taskCtx.Storage.GetFullPath(file1.StoragePath)
	inputPath2 := taskCtx.Storage.GetFullPath(file2.StoragePath)
	updateProgress(ctx, jobID, 20)

	// Create temp output directory
	outputDir, err := os.MkdirTemp("", "compare_")
	if err != nil {
		return markJobFailed(ctx, jobID, "failed to create output directory")
	}
	defer os.RemoveAll(outputDir)

	outputPath := filepath.Join(outputDir, "comparison.pdf")

	updateProgress(ctx, jobID, 40)

	// Compare PDFs
	compareOpts := pdf.CompareOptions{
		InputPath1: inputPath1,
		InputPath2: inputPath2,
		OutputPath: outputPath,
		OutputMode: payload.OutputMode,
	}

	if err := taskCtx.PDF.Compare(ctx, compareOpts); err != nil {
		return markJobFailed(ctx, jobID, fmt.Sprintf("compare failed: %v", err))
	}

	updateProgress(ctx, jobID, 70)

	// Save result to storage
	resultFile, err := os.Open(outputPath)
	if err != nil {
		return markJobFailed(ctx, jobID, "failed to open result file")
	}
	defer resultFile.Close()

	// Generate output filename
	outputName := "comparison.pdf"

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
		log.Printf("[COMPARE] Failed to mark job as completed: %v", err)
		return err
	}

	log.Printf("[COMPARE] Completed job: %s, output: %s", payload.JobID, savedFile.ID)
	return nil
}

// HandleHTMLToPDF handles HTML to PDF conversion tasks
func HandleHTMLToPDF(ctx context.Context, t *asynq.Task) error {
	var payload HTMLToPDFPayload
	if err := json.Unmarshal(t.Payload(), &payload); err != nil {
		return fmt.Errorf("failed to unmarshal payload: %w", err)
	}

	jobID, err := uuid.Parse(payload.JobID)
	if err != nil {
		return fmt.Errorf("invalid job ID: %w", err)
	}

	log.Printf("[HTML-TO-PDF] Starting job: %s", payload.JobID)

	// Mark job as started
	if err := taskCtx.JobRepo.MarkStarted(ctx, jobID); err != nil {
		log.Printf("[HTML-TO-PDF] Failed to mark job as started: %v", err)
	}

	updateProgress(ctx, jobID, 10)

	// Create temp output directory
	outputDir, err := os.MkdirTemp("", "htmltopdf_")
	if err != nil {
		return markJobFailed(ctx, jobID, "failed to create output directory")
	}
	defer os.RemoveAll(outputDir)

	outputPath := filepath.Join(outputDir, "output.pdf")

	updateProgress(ctx, jobID, 30)

	// Convert HTML to PDF
	htmlOpts := pdf.HTMLToPDFOptions{
		URL:             payload.URL,
		HTML:            payload.HTML,
		OutputPath:      outputPath,
		PageSize:        payload.PageSize,
		Orientation:     payload.Orientation,
		MarginTop:       payload.MarginTop,
		MarginBottom:    payload.MarginBottom,
		MarginLeft:      payload.MarginLeft,
		MarginRight:     payload.MarginRight,
		PrintBackground: payload.PrintBackground,
		Scale:           payload.Scale,
	}

	if err := taskCtx.PDF.HTMLToPDF(ctx, htmlOpts); err != nil {
		return markJobFailed(ctx, jobID, fmt.Sprintf("HTML to PDF conversion failed: %v", err))
	}

	updateProgress(ctx, jobID, 70)

	// Save result to storage
	resultFile, err := os.Open(outputPath)
	if err != nil {
		return markJobFailed(ctx, jobID, "failed to open result file")
	}
	defer resultFile.Close()

	// Generate output filename
	outputName := "webpage.pdf"
	if payload.URL != "" {
		// Extract domain from URL for filename
		outputName = "webpage.pdf"
	}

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
		log.Printf("[HTML-TO-PDF] Failed to mark job as completed: %v", err)
		return err
	}

	log.Printf("[HTML-TO-PDF] Completed job: %s, output: %s", payload.JobID, savedFile.ID)
	return nil
}
