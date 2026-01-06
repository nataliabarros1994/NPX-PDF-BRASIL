package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/pdfbrasil/api/internal/config"
	"github.com/pdfbrasil/api/internal/database"
	"github.com/pdfbrasil/api/internal/storage"
	"github.com/pdfbrasil/api/internal/worker"
	"github.com/pdfbrasil/api/internal/worker/tasks"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Connect to database
	db, err := database.Connect(cfg)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer database.Close()
	log.Println("Connected to PostgreSQL")

	// Initialize storage
	store, err := storage.NewLocalStorage(cfg)
	if err != nil {
		log.Fatalf("Failed to initialize storage: %v", err)
	}
	log.Println("Storage initialized")

	// Initialize task context with dependencies
	tasks.InitTaskContext(cfg, db, store)
	log.Println("Task context initialized")

	// Create worker
	w, err := worker.New(cfg)
	if err != nil {
		log.Fatalf("Failed to create worker: %v", err)
	}

	// Create scheduler for periodic tasks
	s, err := worker.NewScheduler(cfg)
	if err != nil {
		log.Fatalf("Failed to create scheduler: %v", err)
	}

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-quit
		log.Println("Shutting down worker and scheduler...")
		w.Shutdown()
		s.Shutdown()
	}()

	// Start scheduler in background
	go func() {
		log.Println("Starting PDF Brasil scheduler (cleanup every hour)...")
		if err := s.Start(); err != nil {
			log.Printf("Scheduler error: %v", err)
		}
	}()

	// Start worker (blocking)
	log.Println("Starting PDF Brasil Asynq worker...")

	if err := w.Run(); err != nil {
		log.Fatalf("Failed to run worker: %v", err)
	}
}
