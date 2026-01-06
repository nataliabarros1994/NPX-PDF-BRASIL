package worker

import (
	"context"
	"log"

	"github.com/hibiken/asynq"

	"github.com/pdfbrasil/api/internal/config"
	"github.com/pdfbrasil/api/internal/worker/tasks"
)

// Task types
const (
	// Phase 1: MVP PDF Tools
	TypePDFMerge    = "pdf:merge"
	TypePDFSplit    = "pdf:split"
	TypePDFCompress = "pdf:compress"
	TypePDFRotate   = "pdf:rotate"
	TypePDFToImage  = "pdf:to-image"
	TypeImageToPDF  = "image:to-pdf"

	// Phase 2: Office Conversions
	TypeOfficeToPDF = "office:to-pdf"
	TypePDFToOffice = "pdf:to-office"

	// Phase 3: Editing & Organization
	TypeWatermark   = "pdf:watermark"
	TypePageNumbers = "pdf:page-numbers"
	TypeOrganize    = "pdf:organize"
	TypeCrop        = "pdf:crop"

	// Phase 4: Security
	TypeProtect = "pdf:protect"
	TypeUnlock  = "pdf:unlock"
	TypeSign    = "pdf:sign"
	TypeRedact  = "pdf:redact"

	// Phase 5: Advanced
	TypeOCR       = "pdf:ocr"
	TypePDFA      = "pdf:pdfa"
	TypeRepair    = "pdf:repair"
	TypeCompare   = "pdf:compare"
	TypeHTMLToPDF = "html:to-pdf"
)

// Worker represents the Asynq worker
type Worker struct {
	server *asynq.Server
	cfg    *config.Config
}

// New creates a new worker instance
func New(cfg *config.Config) (*Worker, error) {
	redisOpt := asynq.RedisClientOpt{
		Addr:     cfg.Redis.Host + ":" + cfg.Redis.Port,
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
	}

	server := asynq.NewServer(
		redisOpt,
		asynq.Config{
			// Maximum number of concurrent workers
			Concurrency: 10,
			// Queue priorities
			Queues: map[string]int{
				"critical": 6,
				"default":  3,
				"low":      1,
			},
			// Error handler
			ErrorHandler: asynq.ErrorHandlerFunc(func(ctx context.Context, task *asynq.Task, err error) {
				log.Printf("Error processing task %s: %v", task.Type(), err)
			}),
			// Logger
			Logger: &workerLogger{},
		},
	)

	return &Worker{
		server: server,
		cfg:    cfg,
	}, nil
}

// Run starts the worker
func (w *Worker) Run() error {
	mux := asynq.NewServeMux()

	// Register Phase 1 task handlers (MVP PDF Tools)
	mux.HandleFunc(TypePDFMerge, tasks.HandlePDFMerge)
	mux.HandleFunc(TypePDFSplit, tasks.HandlePDFSplit)
	mux.HandleFunc(TypePDFCompress, tasks.HandlePDFCompress)
	mux.HandleFunc(TypePDFRotate, tasks.HandlePDFRotate)
	mux.HandleFunc(TypePDFToImage, tasks.HandlePDFToImage)
	mux.HandleFunc(TypeImageToPDF, tasks.HandleImageToPDF)

	// Register Phase 2 task handlers (Office Conversions)
	mux.HandleFunc(TypeOfficeToPDF, tasks.HandleOfficeToPDF)
	mux.HandleFunc(TypePDFToOffice, tasks.HandlePDFToOffice)

	// Register Phase 3 task handlers (Editing & Organization)
	mux.HandleFunc(TypeWatermark, tasks.HandleWatermark)
	mux.HandleFunc(TypePageNumbers, tasks.HandlePageNumbers)
	mux.HandleFunc(TypeOrganize, tasks.HandleOrganize)
	mux.HandleFunc(TypeCrop, tasks.HandleCrop)

	// Register Phase 4 task handlers (Security)
	mux.HandleFunc(TypeProtect, tasks.HandleProtect)
	mux.HandleFunc(TypeUnlock, tasks.HandleUnlock)
	mux.HandleFunc(TypeSign, tasks.HandleSign)
	mux.HandleFunc(TypeRedact, tasks.HandleRedact)

	// Register Phase 5 task handlers (Advanced)
	mux.HandleFunc(TypeOCR, tasks.HandleOCR)
	mux.HandleFunc(TypePDFA, tasks.HandlePDFA)
	mux.HandleFunc(TypeRepair, tasks.HandleRepair)
	mux.HandleFunc(TypeCompare, tasks.HandleCompare)
	mux.HandleFunc(TypeHTMLToPDF, tasks.HandleHTMLToPDF)

	// Register system tasks
	mux.HandleFunc(tasks.TypeCleanup, tasks.HandleCleanup)

	return w.server.Run(mux)
}

// Shutdown gracefully shuts down the worker
func (w *Worker) Shutdown() {
	w.server.Shutdown()
}

// workerLogger implements asynq.Logger interface
type workerLogger struct{}

func (l *workerLogger) Debug(args ...interface{}) {
	log.Println(args...)
}

func (l *workerLogger) Info(args ...interface{}) {
	log.Println(args...)
}

func (l *workerLogger) Warn(args ...interface{}) {
	log.Println(args...)
}

func (l *workerLogger) Error(args ...interface{}) {
	log.Println(args...)
}

func (l *workerLogger) Fatal(args ...interface{}) {
	log.Fatal(args...)
}
