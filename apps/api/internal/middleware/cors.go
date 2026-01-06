package middleware

import (
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"

	"github.com/pdfbrasil/api/internal/config"
)

// CORSMiddleware creates a CORS middleware with appropriate configuration
func CORSMiddleware(cfg *config.Config) fiber.Handler {
	allowedOrigins := "http://localhost:3000"

	if cfg.Environment == "production" {
		allowedOrigins = "https://pdfbrasil.com.br,https://www.pdfbrasil.com.br"
	} else if cfg.Environment == "staging" {
		allowedOrigins = "https://staging.pdfbrasil.com.br,http://localhost:3000"
	}

	return cors.New(cors.Config{
		AllowOrigins:     allowedOrigins,
		AllowMethods:     "GET,POST,PUT,PATCH,DELETE,OPTIONS",
		AllowHeaders:     "Origin,Content-Type,Accept,Authorization,X-Request-ID",
		AllowCredentials: true,
		MaxAge:           86400, // 24 hours
	})
}
