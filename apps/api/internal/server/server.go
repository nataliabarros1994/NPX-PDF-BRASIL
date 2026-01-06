package server

import (
	"log"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/gofiber/fiber/v2/middleware/requestid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/pdfbrasil/api/internal/cache"
	"github.com/pdfbrasil/api/internal/config"
	"github.com/pdfbrasil/api/internal/database"
	"github.com/pdfbrasil/api/internal/handler"
	"github.com/pdfbrasil/api/internal/handler/tools"
	"github.com/pdfbrasil/api/internal/middleware"
	"github.com/pdfbrasil/api/internal/queue"
	"github.com/pdfbrasil/api/internal/repository/postgres"
	"github.com/pdfbrasil/api/internal/service/admin"
	"github.com/pdfbrasil/api/internal/service/auth"
	"github.com/pdfbrasil/api/internal/service/email"
	"github.com/pdfbrasil/api/internal/service/payment"
	"github.com/pdfbrasil/api/internal/service/usage"
)

// Server wraps the Fiber app and dependencies
type Server struct {
	app  *fiber.App
	cfg  *config.Config
	db   *pgxpool.Pool
}

// New creates a new server instance with all dependencies
func New(cfg *config.Config) (*Server, error) {
	// Connect to database
	db, err := database.Connect(cfg)
	if err != nil {
		return nil, err
	}
	log.Println("Connected to PostgreSQL")

	// Connect to Redis
	_, err = cache.Connect(cfg)
	if err != nil {
		return nil, err
	}
	log.Println("Connected to Redis")

	// Connect to Asynq
	_, err = queue.Connect(cfg)
	if err != nil {
		return nil, err
	}
	log.Println("Connected to Asynq")

	// Create Fiber app
	app := fiber.New(fiber.Config{
		AppName:       "PDF Brasil API",
		ServerHeader:  "PDF Brasil",
		CaseSensitive: true,
		StrictRouting: true,
		ReadTimeout:   30 * time.Second,
		WriteTimeout:  30 * time.Second,
		IdleTimeout:   120 * time.Second,
		BodyLimit:     int(cfg.Storage.MaxFileSize),
		ErrorHandler:  errorHandler,
	})

	// Apply global middleware
	app.Use(recover.New())
	app.Use(requestid.New())
	app.Use(logger.New(logger.Config{
		Format:     "${time} | ${status} | ${latency} | ${ip} | ${method} | ${path}\n",
		TimeFormat: "2006-01-02 15:04:05",
	}))

	// Metrics middleware (must be early to capture all requests)
	app.Use(middleware.MetricsMiddleware())

	// Security middleware (replaces helmet with enhanced security headers)
	app.Use(middleware.RequestSanitizerMiddleware())
	app.Use(middleware.SecurityHeadersMiddleware(cfg))
	app.Use(middleware.CORSMiddleware(cfg))
	app.Use(middleware.RateLimitMiddleware())

	// Setup routes with dependencies
	setupRoutes(app, cfg, db)

	return &Server{
		app: app,
		cfg: cfg,
		db:  db,
	}, nil
}

// Listen starts the server
func (s *Server) Listen(addr string) error {
	return s.app.Listen(addr)
}

// Shutdown gracefully shuts down the server
func (s *Server) Shutdown() error {
	// Close connections (errors logged but not returned)
	database.Close() // database.Close doesn't return error

	if err := cache.Close(); err != nil {
		log.Printf("Error closing cache: %v", err)
	}
	if err := queue.Close(); err != nil {
		log.Printf("Error closing queue: %v", err)
	}

	return s.app.Shutdown()
}

// setupRoutes configures all routes with handlers
func setupRoutes(app *fiber.App, cfg *config.Config, db *pgxpool.Pool) {
	// Create repositories
	userRepo := postgres.NewUserRepository(db)
	jobRepo := postgres.NewJobRepository(db)
	fileRepo := postgres.NewFileRepository(db)
	adminRepo := postgres.NewAdminRepository(db)

	// Create services
	emailService := email.NewService(&cfg.Email)
	authService := auth.NewService(userRepo, cfg)
	usageService := usage.NewService(db)
	paymentService := payment.NewService(cfg, userRepo, emailService)
	adminService := admin.NewService(adminRepo, userRepo, cfg)

	// Create handlers
	fileHandler := handler.NewFileHandler(fileRepo, cfg)
	jobHandler := handler.NewJobHandler(jobRepo, fileRepo)
	authHandler := handler.NewAuthHandler(authService, emailService, cfg)
	userHandler := handler.NewUserHandler(usageService)
	paymentHandler := handler.NewPaymentHandler(paymentService, cfg)
	adminHandler := handler.NewAdminHandler(adminService, cfg)

	// Tool handlers - Phase 1: MVP
	mergeHandler := tools.NewMergeHandler(jobRepo, fileRepo)
	splitHandler := tools.NewSplitHandler(jobRepo, fileRepo)
	compressHandler := tools.NewCompressHandler(jobRepo, fileRepo)
	rotateHandler := tools.NewRotateHandler(jobRepo, fileRepo)
	pdfToImageHandler := tools.NewPDFToImageHandler(jobRepo, fileRepo)
	imageToPDFHandler := tools.NewImageToPDFHandler(jobRepo, fileRepo)

	// Tool handlers - Phase 2: Office Conversions
	wordToPDFHandler := tools.NewWordToPDFHandler(jobRepo, fileRepo)
	excelToPDFHandler := tools.NewExcelToPDFHandler(jobRepo, fileRepo)
	powerPointToPDFHandler := tools.NewPowerPointToPDFHandler(jobRepo, fileRepo)
	pdfToWordHandler := tools.NewPDFToWordHandler(jobRepo, fileRepo)
	pdfToExcelHandler := tools.NewPDFToExcelHandler(jobRepo, fileRepo)
	pdfToPowerPointHandler := tools.NewPDFToPowerPointHandler(jobRepo, fileRepo)

	// Tool handlers - Phase 3: Editing & Organization
	watermarkHandler := tools.NewWatermarkHandler(jobRepo, fileRepo)
	pageNumbersHandler := tools.NewPageNumbersHandler(jobRepo, fileRepo)
	organizeHandler := tools.NewOrganizeHandler(jobRepo, fileRepo)
	cropHandler := tools.NewCropHandler(jobRepo, fileRepo)

	// Tool handlers - Phase 4: Security
	protectHandler := tools.NewProtectHandler(jobRepo, fileRepo)
	unlockHandler := tools.NewUnlockHandler(jobRepo, fileRepo)
	signHandler := tools.NewSignHandler(jobRepo, fileRepo)
	redactHandler := tools.NewRedactHandler(jobRepo, fileRepo)

	// Tool handlers - Phase 5: Advanced
	ocrHandler := tools.NewOCRHandler(jobRepo, fileRepo)
	pdfaHandler := tools.NewPDFAHandler(jobRepo, fileRepo)
	repairHandler := tools.NewRepairHandler(jobRepo, fileRepo)
	compareHandler := tools.NewCompareHandler(jobRepo, fileRepo)
	htmlToPDFHandler := tools.NewHTMLToPDFHandler(jobRepo, fileRepo)

	// Health check (root level - no auth)
	app.Get("/health", handler.HealthCheck)

	// Prometheus metrics endpoint (no auth - for monitoring)
	app.Get("/metrics", middleware.MetricsHandler())

	// API v1 routes
	v1 := app.Group("/api/v1")

	// Health check with details
	v1.Get("/health", handler.HealthCheckDetailed(cfg))

	// File routes (with optional auth to track user)
	files := v1.Group("/files")
	files.Use(middleware.OptionalAuthMiddleware(cfg))
	files.Use(middleware.UploadRateLimitMiddleware())
	files.Use(middleware.UploadBodyLimitMiddleware()) // 100MB limit for uploads
	files.Post("/upload", fileHandler.Upload)
	files.Get("/:id", fileHandler.GetByID)
	files.Delete("/:id", fileHandler.Delete)

	// Download routes (with optional auth for ownership verification)
	downloads := v1.Group("/downloads")
	downloads.Use(middleware.OptionalAuthMiddleware(cfg))
	downloads.Get("/:id", fileHandler.Download)

	// Tools routes (with optional auth)
	toolsGroup := v1.Group("/tools")
	toolsGroup.Use(middleware.OptionalAuthMiddleware(cfg))

	// Phase 1: MVP PDF Tools
	toolsGroup.Post("/merge", mergeHandler.Handle)
	toolsGroup.Post("/split", splitHandler.Handle)
	toolsGroup.Post("/compress", compressHandler.Handle)
	toolsGroup.Post("/rotate", rotateHandler.Handle)
	toolsGroup.Post("/pdf-to-image", pdfToImageHandler.Handle)
	toolsGroup.Post("/image-to-pdf", imageToPDFHandler.Handle)

	// Phase 2: Office Conversions
	toolsGroup.Post("/word-to-pdf", wordToPDFHandler.Handle)
	toolsGroup.Post("/excel-to-pdf", excelToPDFHandler.Handle)
	toolsGroup.Post("/powerpoint-to-pdf", powerPointToPDFHandler.Handle)
	toolsGroup.Post("/pdf-to-word", pdfToWordHandler.Handle)
	toolsGroup.Post("/pdf-to-excel", pdfToExcelHandler.Handle)
	toolsGroup.Post("/pdf-to-powerpoint", pdfToPowerPointHandler.Handle)

	// Phase 3: Editing & Organization
	toolsGroup.Post("/watermark", watermarkHandler.Handle)
	toolsGroup.Post("/page-numbers", pageNumbersHandler.Handle)
	toolsGroup.Post("/organize", organizeHandler.Handle)
	toolsGroup.Post("/crop", cropHandler.Handle)

	// Phase 4: Security
	toolsGroup.Post("/protect", protectHandler.Handle)
	toolsGroup.Post("/unlock", unlockHandler.Handle)
	toolsGroup.Post("/sign", signHandler.Handle)
	toolsGroup.Post("/redact", redactHandler.Handle)

	// Phase 5: Advanced
	toolsGroup.Post("/ocr", ocrHandler.Handle)
	toolsGroup.Post("/pdfa", pdfaHandler.Handle)
	toolsGroup.Post("/repair", repairHandler.Handle)
	toolsGroup.Post("/compare", compareHandler.Handle)
	toolsGroup.Post("/html-to-pdf", htmlToPDFHandler.Handle)

	// Job routes (with optional auth for ownership verification)
	jobs := v1.Group("/jobs")
	jobs.Use(middleware.OptionalAuthMiddleware(cfg))
	jobs.Get("/:id", jobHandler.GetStatus)
	jobs.Delete("/:id", jobHandler.Cancel)

	// Protected job list (requires auth)
	jobsProtected := v1.Group("/jobs")
	jobsProtected.Use(middleware.AuthMiddleware(cfg))
	jobsProtected.Get("/", jobHandler.List)

	// Auth routes (with JSON body limit)
	authGroup := v1.Group("/auth")
	authGroup.Use(middleware.JSONBodyLimitMiddleware()) // 256KB limit for JSON
	authGroup.Post("/register", authHandler.Register)
	authGroup.Post("/login", authHandler.Login)
	authGroup.Post("/refresh", authHandler.Refresh)

	// Protected auth routes (logout requires authentication)
	authProtected := v1.Group("/auth")
	authProtected.Use(middleware.AuthMiddleware(cfg))
	authProtected.Post("/logout", authHandler.Logout)

	// User routes (protected)
	users := v1.Group("/users")
	users.Use(middleware.AuthMiddleware(cfg))
	users.Use(middleware.JSONBodyLimitMiddleware()) // 256KB limit for JSON
	users.Get("/me", authHandler.GetMe)
	users.Patch("/me/password", authHandler.UpdatePassword)
	users.Get("/me/usage", userHandler.GetUsage)

	// Payment routes
	payments := v1.Group("/payments")
	payments.Use(middleware.WebhookBodyLimitMiddleware()) // 64KB limit for webhooks
	payments.Post("/webhook", paymentHandler.Webhook) // ASAAS webhook (public)

	// Protected payment routes
	paymentsProtected := v1.Group("/payments")
	paymentsProtected.Use(middleware.AuthMiddleware(cfg))
	paymentsProtected.Use(middleware.JSONBodyLimitMiddleware()) // 256KB limit for JSON
	paymentsProtected.Post("/checkout", paymentHandler.Checkout)
	paymentsProtected.Get("/subscription", paymentHandler.GetSubscription)
	paymentsProtected.Delete("/subscription", paymentHandler.CancelSubscription)

	// Admin routes (protected - requires auth + admin role)
	adminGroup := v1.Group("/admin")
	adminGroup.Use(middleware.AuthMiddleware(cfg))
	adminGroup.Use(middleware.AdminMiddleware(adminRepo))
	adminGroup.Use(middleware.JSONBodyLimitMiddleware()) // 256KB limit for JSON

	// Admin metrics
	adminGroup.Get("/metrics/overview", adminHandler.GetMetricsOverview)

	// Admin users
	adminGroup.Get("/users", adminHandler.GetUsers)
	adminGroup.Get("/users/:id", adminHandler.GetUser)
	adminGroup.Patch("/users/:id/plan", adminHandler.UpdateUserPlan)
	adminGroup.Patch("/users/:id/status", adminHandler.UpdateUserStatus)

	// Admin revenue
	adminGroup.Get("/revenue", adminHandler.GetRevenue)

	// Admin payments
	adminGroup.Get("/payments", adminHandler.GetPayments)
	adminGroup.Post("/payments/:id/retry", adminHandler.RetryPayment)

	// Admin subscriptions
	adminGroup.Get("/subscriptions", adminHandler.GetSubscriptions)

	// Admin usage
	adminGroup.Get("/usage", adminHandler.GetUsage)

	// Admin audit logs
	adminGroup.Get("/audit", adminHandler.GetAuditLogs)
}

// notImplemented returns a 501 Not Implemented response
func notImplemented(c *fiber.Ctx) error {
	return c.Status(fiber.StatusNotImplemented).JSON(fiber.Map{
		"success": false,
		"error": fiber.Map{
			"code":    "NOT_IMPLEMENTED",
			"message": "This endpoint is not yet implemented",
		},
	})
}

// errorHandler handles all errors
func errorHandler(c *fiber.Ctx, err error) error {
	code := fiber.StatusInternalServerError
	message := "Internal Server Error"

	if e, ok := err.(*fiber.Error); ok {
		code = e.Code
		message = e.Message
	}

	return c.Status(code).JSON(fiber.Map{
		"success": false,
		"error": fiber.Map{
			"code":    code,
			"message": message,
		},
	})
}
