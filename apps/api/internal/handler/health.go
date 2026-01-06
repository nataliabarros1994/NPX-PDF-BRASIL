package handler

import (
	"context"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"github.com/pdfbrasil/api/internal/config"
)

// HealthResponse represents the health check response
type HealthResponse struct {
	Status    string            `json:"status"`
	Timestamp string            `json:"timestamp"`
	Services  map[string]string `json:"services,omitempty"`
}

// HealthCheck returns a simple health status
func HealthCheck(c *fiber.Ctx) error {
	return c.JSON(HealthResponse{
		Status:    "ok",
		Timestamp: time.Now().UTC().Format(time.RFC3339),
	})
}

// HealthCheckDetailed returns detailed health status including dependencies
func HealthCheckDetailed(cfg *config.Config) fiber.Handler {
	return func(c *fiber.Ctx) error {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		services := make(map[string]string)
		overallStatus := "ok"

		// Check PostgreSQL
		dbStatus := checkPostgres(ctx, cfg)
		services["postgres"] = dbStatus
		if dbStatus != "ok" {
			overallStatus = "degraded"
		}

		// Check Redis
		redisStatus := checkRedis(ctx, cfg)
		services["redis"] = redisStatus
		if redisStatus != "ok" {
			overallStatus = "degraded"
		}

		statusCode := fiber.StatusOK
		if overallStatus != "ok" {
			statusCode = fiber.StatusServiceUnavailable
		}

		return c.Status(statusCode).JSON(HealthResponse{
			Status:    overallStatus,
			Timestamp: time.Now().UTC().Format(time.RFC3339),
			Services:  services,
		})
	}
}

// checkPostgres checks PostgreSQL connectivity
func checkPostgres(ctx context.Context, cfg *config.Config) string {
	pool, err := pgxpool.New(ctx, cfg.Database.URL)
	if err != nil {
		return "error: " + err.Error()
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		return "error: " + err.Error()
	}

	return "ok"
}

// checkRedis checks Redis connectivity
func checkRedis(ctx context.Context, cfg *config.Config) string {
	rdb := redis.NewClient(&redis.Options{
		Addr:     cfg.Redis.Host + ":" + cfg.Redis.Port,
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
	})
	defer rdb.Close()

	if _, err := rdb.Ping(ctx).Result(); err != nil {
		return "error: " + err.Error()
	}

	return "ok"
}
