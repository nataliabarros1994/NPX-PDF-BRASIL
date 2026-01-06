package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/pdfbrasil/api/internal/config"
	"github.com/pdfbrasil/api/internal/server"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Create and configure server
	srv, err := server.New(cfg)
	if err != nil {
		log.Fatalf("Failed to create server: %v", err)
	}

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-quit
		log.Println("Shutting down server...")
		if err := srv.Shutdown(); err != nil {
			log.Printf("Error during shutdown: %v", err)
		}
	}()

	// Start server
	addr := cfg.API.Host + ":" + cfg.API.Port
	log.Printf("Starting PDF Brasil API server on %s", addr)

	if err := srv.Listen(addr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
