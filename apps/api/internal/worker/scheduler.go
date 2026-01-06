package worker

import (
	"log"

	"github.com/hibiken/asynq"

	"github.com/pdfbrasil/api/internal/config"
	"github.com/pdfbrasil/api/internal/worker/tasks"
)

// Scheduler represents the Asynq scheduler for periodic tasks
type Scheduler struct {
	scheduler *asynq.Scheduler
	cfg       *config.Config
}

// NewScheduler creates a new scheduler instance
func NewScheduler(cfg *config.Config) (*Scheduler, error) {
	redisOpt := asynq.RedisClientOpt{
		Addr:     cfg.Redis.Host + ":" + cfg.Redis.Port,
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
	}

	scheduler := asynq.NewScheduler(
		redisOpt,
		&asynq.SchedulerOpts{
			Logger: &schedulerLogger{},
		},
	)

	return &Scheduler{
		scheduler: scheduler,
		cfg:       cfg,
	}, nil
}

// Start registers and starts all scheduled tasks
func (s *Scheduler) Start() error {
	// Register cleanup task - runs every hour
	cleanupTask := asynq.NewTask(tasks.TypeCleanup, nil)
	entryID, err := s.scheduler.Register("@every 1h", cleanupTask)
	if err != nil {
		return err
	}
	log.Printf("Registered cleanup task with entry ID: %s", entryID)

	// You can add more scheduled tasks here
	// For example, daily reports, weekly summaries, etc.

	return s.scheduler.Run()
}

// Shutdown gracefully shuts down the scheduler
func (s *Scheduler) Shutdown() {
	s.scheduler.Shutdown()
}

// schedulerLogger implements asynq.Logger interface for scheduler
type schedulerLogger struct{}

func (l *schedulerLogger) Debug(args ...interface{}) {
	log.Println("[Scheduler]", args)
}

func (l *schedulerLogger) Info(args ...interface{}) {
	log.Println("[Scheduler]", args)
}

func (l *schedulerLogger) Warn(args ...interface{}) {
	log.Println("[Scheduler]", args)
}

func (l *schedulerLogger) Error(args ...interface{}) {
	log.Println("[Scheduler]", args)
}

func (l *schedulerLogger) Fatal(args ...interface{}) {
	log.Fatal("[Scheduler]", args)
}
