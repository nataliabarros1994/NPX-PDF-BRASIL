package queue

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/hibiken/asynq"

	"github.com/pdfbrasil/api/internal/config"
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
	TypeFileCleanup = "file:cleanup"

	// Phase 2: Office Conversions
	TypeOfficeToPDF = "office:to-pdf" // Word, Excel, PowerPoint → PDF
	TypePDFToOffice = "pdf:to-office" // PDF → Word, Excel, PowerPoint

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

// Queue priorities
const (
	QueueCritical = "critical"
	QueueDefault  = "default"
	QueueLow      = "low"
)

var (
	client    *asynq.Client
	inspector *asynq.Inspector
	once      sync.Once
)

// Connect creates the Asynq client
func Connect(cfg *config.Config) (*asynq.Client, error) {
	var err error

	once.Do(func() {
		redisOpt := asynq.RedisClientOpt{
			Addr:     cfg.Redis.Host + ":" + cfg.Redis.Port,
			Password: cfg.Redis.Password,
			DB:       cfg.Redis.DB,
		}

		client = asynq.NewClient(redisOpt)
		inspector = asynq.NewInspector(redisOpt)
	})

	return client, err
}

// GetClient returns the Asynq client
func GetClient() *asynq.Client {
	return client
}

// GetInspector returns the Asynq inspector
func GetInspector() *asynq.Inspector {
	return inspector
}

// Close closes the Asynq client
func Close() error {
	if client != nil {
		return client.Close()
	}
	return nil
}

// EnqueueOptions configures task enqueueing
type EnqueueOptions struct {
	Queue      string
	MaxRetries int
	Timeout    time.Duration
	Deadline   time.Time
	UniqueKey  string
	UniqueTTL  time.Duration
}

// DefaultOptions returns default enqueue options
func DefaultOptions() EnqueueOptions {
	return EnqueueOptions{
		Queue:      QueueDefault,
		MaxRetries: 3,
		Timeout:    5 * time.Minute,
	}
}

// PremiumOptions returns options for premium users (higher priority)
func PremiumOptions() EnqueueOptions {
	return EnqueueOptions{
		Queue:      QueueCritical,
		MaxRetries: 5,
		Timeout:    10 * time.Minute,
	}
}

// Enqueue adds a task to the queue
func Enqueue(ctx context.Context, taskType string, payload interface{}, opts EnqueueOptions) (*asynq.TaskInfo, error) {
	if client == nil {
		return nil, fmt.Errorf("asynq client not initialized")
	}

	data, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal payload: %w", err)
	}

	task := asynq.NewTask(taskType, data)

	asynqOpts := []asynq.Option{
		asynq.Queue(opts.Queue),
		asynq.MaxRetry(opts.MaxRetries),
		asynq.Timeout(opts.Timeout),
	}

	if !opts.Deadline.IsZero() {
		asynqOpts = append(asynqOpts, asynq.Deadline(opts.Deadline))
	}

	if opts.UniqueKey != "" {
		ttl := opts.UniqueTTL
		if ttl == 0 {
			ttl = time.Hour
		}
		asynqOpts = append(asynqOpts, asynq.Unique(ttl))
	}

	return client.EnqueueContext(ctx, task, asynqOpts...)
}

// GetTaskInfo retrieves information about a task
func GetTaskInfo(queueName, taskID string) (*asynq.TaskInfo, error) {
	if inspector == nil {
		return nil, fmt.Errorf("asynq inspector not initialized")
	}
	return inspector.GetTaskInfo(queueName, taskID)
}

// CancelTask cancels a task
func CancelTask(taskID string) error {
	if inspector == nil {
		return fmt.Errorf("asynq inspector not initialized")
	}
	return inspector.CancelProcessing(taskID)
}

// EnqueueTask is a simplified helper for enqueueing tasks with default options
func EnqueueTask(taskType string, payload []byte) error {
	if client == nil {
		return fmt.Errorf("asynq client not initialized")
	}

	task := asynq.NewTask(taskType, payload)
	opts := DefaultOptions()

	_, err := client.Enqueue(task,
		asynq.Queue(opts.Queue),
		asynq.MaxRetry(opts.MaxRetries),
		asynq.Timeout(opts.Timeout),
	)
	return err
}
