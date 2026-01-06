package config

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

// Config holds all configuration for the application
type Config struct {
	Environment string
	API         APIConfig
	Database    DatabaseConfig
	Redis       RedisConfig
	JWT         JWTConfig
	Storage     StorageConfig
	Payment     PaymentConfig
	Email       EmailConfig
}

// EmailConfig holds SMTP email configuration
type EmailConfig struct {
	SMTPHost     string
	SMTPPort     string
	SMTPUser     string
	SMTPPassword string
	FromAddress  string
	FromName     string
	Enabled      bool
}

// PaymentConfig holds ASAAS payment configuration
type PaymentConfig struct {
	AsaasAPIKey     string
	AsaasWebhookKey string
}

// APIConfig holds API server configuration
type APIConfig struct {
	Host string
	Port string
}

// DatabaseConfig holds PostgreSQL configuration
type DatabaseConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	Name     string
	SSLMode  string
	URL      string
}

// RedisConfig holds Redis configuration
type RedisConfig struct {
	Host     string
	Port     string
	Password string
	DB       int
	URL      string
}

// JWTConfig holds JWT configuration
type JWTConfig struct {
	Secret        string
	AccessExpiry  time.Duration
	RefreshExpiry time.Duration
}

// StorageConfig holds file storage configuration
type StorageConfig struct {
	UploadDir          string
	MaxFileSize        int64
	FileRetentionHours int
}

// Load loads configuration from environment variables
func Load() (*Config, error) {
	// Load .env file if it exists
	_ = godotenv.Load()

	env := getEnv("GO_ENV", "development")

	// JWT secret handling with production safety
	jwtSecret := os.Getenv("JWT_SECRET")
	if env == "production" {
		if jwtSecret == "" {
			return nil, fmt.Errorf("JWT_SECRET environment variable is required in production")
		}
		if len(jwtSecret) < 32 {
			return nil, fmt.Errorf("JWT_SECRET must be at least 32 characters in production")
		}
		if jwtSecret == "change-me-in-production" {
			return nil, fmt.Errorf("JWT_SECRET must be changed from default value in production")
		}
	} else if jwtSecret == "" {
		jwtSecret = "dev-secret-do-not-use-in-production" // #nosec G101 - intentional dev-only default, production requires JWT_SECRET env var
	}

	cfg := &Config{
		Environment: env,
		API: APIConfig{
			Host: getEnv("API_HOST", "0.0.0.0"),
			Port: getEnv("API_PORT", "8080"),
		},
		Database: DatabaseConfig{
			Host:     getEnv("DB_HOST", "localhost"),
			Port:     getEnv("DB_PORT", "5432"),
			User:     getEnv("DB_USER", "pdfbrasil"),
			Password: getEnv("DB_PASSWORD", "pdfbrasil_dev"),
			Name:     getEnv("DB_NAME", "pdfbrasil"),
			SSLMode:  getEnv("DB_SSL_MODE", "disable"),
		},
		Redis: RedisConfig{
			Host:     getEnv("REDIS_HOST", "localhost"),
			Port:     getEnv("REDIS_PORT", "6379"),
			Password: getEnv("REDIS_PASSWORD", ""),
			DB:       getEnvInt("REDIS_DB", 0),
		},
		JWT: JWTConfig{
			Secret:        jwtSecret,
			AccessExpiry:  getEnvDuration("JWT_ACCESS_EXPIRY", 15*time.Minute),
			RefreshExpiry: getEnvDuration("JWT_REFRESH_EXPIRY", 7*24*time.Hour),
		},
		Storage: StorageConfig{
			UploadDir:          getEnv("UPLOAD_DIR", "./uploads"),
			MaxFileSize:        getEnvInt64("MAX_FILE_SIZE", 100*1024*1024), // 100MB
			FileRetentionHours: getEnvInt("FILE_RETENTION_HOURS", 24),
		},
		Payment: PaymentConfig{
			AsaasAPIKey:     getEnv("ASAAS_API_KEY", ""),
			AsaasWebhookKey: getEnv("ASAAS_WEBHOOK_KEY", ""),
		},
		Email: EmailConfig{
			SMTPHost:     getEnv("SMTP_HOST", "localhost"),
			SMTPPort:     getEnv("SMTP_PORT", "1025"),
			SMTPUser:     getEnv("SMTP_USER", ""),
			SMTPPassword: getEnv("SMTP_PASSWORD", ""),
			FromAddress:  getEnv("EMAIL_FROM_ADDRESS", "noreply@pdfbrasil.com.br"),
			FromName:     getEnv("EMAIL_FROM_NAME", "PDF Brasil"),
			Enabled:      getEnv("EMAIL_ENABLED", "false") == "true",
		},
	}

	// Build connection URLs
	cfg.Database.URL = fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=%s",
		cfg.Database.User,
		cfg.Database.Password,
		cfg.Database.Host,
		cfg.Database.Port,
		cfg.Database.Name,
		cfg.Database.SSLMode,
	)

	if cfg.Redis.Password != "" {
		cfg.Redis.URL = fmt.Sprintf("redis://:%s@%s:%s/%d",
			cfg.Redis.Password, cfg.Redis.Host, cfg.Redis.Port, cfg.Redis.DB)
	} else {
		cfg.Redis.URL = fmt.Sprintf("redis://%s:%s/%d",
			cfg.Redis.Host, cfg.Redis.Port, cfg.Redis.DB)
	}

	return cfg, nil
}

// Helper functions

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}

func getEnvInt64(key string, defaultValue int64) int64 {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.ParseInt(value, 10, 64); err == nil {
			return intValue
		}
	}
	return defaultValue
}

func getEnvDuration(key string, defaultValue time.Duration) time.Duration {
	if value := os.Getenv(key); value != "" {
		if duration, err := time.ParseDuration(value); err == nil {
			return duration
		}
	}
	return defaultValue
}
