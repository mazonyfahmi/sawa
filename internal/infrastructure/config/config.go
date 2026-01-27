package config

import (
	"fmt"
	"time"

	"github.com/kelseyhightower/envconfig"
)

// Config holds all application configuration
type Config struct {
	Env       string `envconfig:"ENV" default:"development"`
	Server    ServerConfig
	Database  DatabaseConfig
	JWT       JWTConfig
	S3        S3Config
	CORS      CORSConfig
	RateLimit RateLimitConfig
	Scheduler SchedulerConfig
	Email     EmailConfig
	Gemini    GeminiConfig
}

// GeminiConfig holds settings for Google Gemini AI
type GeminiConfig struct {
	APIKey string `envconfig:"GEMINI_API_KEY" required:"false"` // Optional for now
}

// ServerConfig holds HTTP server settings
type ServerConfig struct {
	Host string `envconfig:"SERVER_HOST" default:"0.0.0.0"`
	Port int    `envconfig:"SERVER_PORT" default:"8080"`
}

func (s ServerConfig) Address() string {
	return fmt.Sprintf("%s:%d", s.Host, s.Port)
}

// DatabaseConfig holds PostgreSQL connection settings
type DatabaseConfig struct {
	Host        string        `envconfig:"DB_HOST" default:"localhost"`
	Port        int           `envconfig:"DB_PORT" default:"5432"`
	User        string        `envconfig:"DB_USER" default:"sawaa"`
	Password    string        `envconfig:"DB_PASSWORD" default:"sawaa"`
	Database    string        `envconfig:"DB_NAME" default:"sawaa"`
	SSLMode     string        `envconfig:"DB_SSLMODE" default:"disable"`
	MaxConns    int32         `envconfig:"DB_MAX_CONNS" default:"25"`
	MinConns    int32         `envconfig:"DB_MIN_CONNS" default:"5"`
	MaxConnLife time.Duration `envconfig:"DB_MAX_CONN_LIFE" default:"1h"`
	MaxConnIdle time.Duration `envconfig:"DB_MAX_CONN_IDLE" default:"30m"`
	HealthCheck time.Duration `envconfig:"DB_HEALTH_CHECK" default:"1m"`
}

func (d DatabaseConfig) DSN() string {
	return fmt.Sprintf(
		"postgres://%s:%s@%s:%d/%s?sslmode=%s",
		d.User, d.Password, d.Host, d.Port, d.Database, d.SSLMode,
	)
}

// JWTConfig holds JWT authentication settings
type JWTConfig struct {
	SecretKey          string        `envconfig:"JWT_SECRET" required:"true"`
	AccessTokenExpiry  time.Duration `envconfig:"JWT_ACCESS_EXPIRY" default:"15m"`
	RefreshTokenExpiry time.Duration `envconfig:"JWT_REFRESH_EXPIRY" default:"168h"` // 7 days
	Issuer             string        `envconfig:"JWT_ISSUER" default:"sawaa"`
}

// S3Config holds S3-compatible storage settings
type S3Config struct {
	Endpoint        string        `envconfig:"S3_ENDPOINT" default:"http://localhost:9000"`
	Region          string        `envconfig:"S3_REGION" default:"us-east-1"`
	AccessKeyID     string        `envconfig:"S3_ACCESS_KEY" default:"minioadmin"`
	SecretAccessKey string        `envconfig:"S3_SECRET_KEY" default:"minioadmin"`
	BucketReceipts  string        `envconfig:"S3_BUCKET_RECEIPTS" default:"receipts"`
	BucketDocuments string        `envconfig:"S3_BUCKET_DOCUMENTS" default:"documents"`
	BucketServices  string        `envconfig:"S3_BUCKET_SERVICES" default:"service-images"`
	UsePathStyle    bool          `envconfig:"S3_PATH_STYLE" default:"true"` // Required for MinIO
	PresignExpiry   time.Duration `envconfig:"S3_PRESIGN_EXPIRY" default:"15m"`
}

// CORSConfig holds CORS settings
type CORSConfig struct {
	AllowedOrigins   []string `envconfig:"CORS_ORIGINS" default:"http://localhost:3000"`
	AllowedMethods   []string `envconfig:"CORS_METHODS" default:"GET,POST,PUT,DELETE,OPTIONS,PATCH"`
	AllowedHeaders   []string `envconfig:"CORS_HEADERS" default:"Accept,Authorization,Content-Type,X-Request-ID"`
	ExposedHeaders   []string `envconfig:"CORS_EXPOSED" default:"X-Request-ID"`
	AllowCredentials bool     `envconfig:"CORS_CREDENTIALS" default:"true"`
	MaxAge           int      `envconfig:"CORS_MAX_AGE" default:"300"`
}

// RateLimitConfig holds rate limiting settings
type RateLimitConfig struct {
	RequestsPerMinute int `envconfig:"RATE_LIMIT_RPM" default:"100"`
	BurstSize         int `envconfig:"RATE_LIMIT_BURST" default:"20"`
}

// SchedulerConfig holds background job scheduler settings
type SchedulerConfig struct {
	ExpireOrdersCron  string `envconfig:"SCHEDULER_EXPIRE_ORDERS" default:"*/5 * * * *"` // Every 5 min
	CleanupCron       string `envconfig:"SCHEDULER_CLEANUP" default:"0 2 * * *"`         // Daily at 2 AM
	NotificationsCron string `envconfig:"SCHEDULER_NOTIFICATIONS" default:"* * * * *"`   // Every minute
	OrderExpiryHours  int    `envconfig:"ORDER_EXPIRY_HOURS" default:"48"`
	RetentionDays     int    `envconfig:"RETENTION_DAYS" default:"30"`
}

// EmailConfig holds email/SMTP settings
type EmailConfig struct {
	SMTPHost     string `envconfig:"SMTP_HOST" default:"localhost"`
	SMTPPort     int    `envconfig:"SMTP_PORT" default:"1025"`
	SMTPUser     string `envconfig:"SMTP_USER" default:""`
	SMTPPassword string `envconfig:"SMTP_PASSWORD" default:""`
	FromAddress  string `envconfig:"EMAIL_FROM" default:"noreply@sawaa.com"`
	FromName     string `envconfig:"EMAIL_FROM_NAME" default:"SAWAA"`
}

// Load reads configuration from environment variables
func Load() (*Config, error) {
	var cfg Config
	if err := envconfig.Process("", &cfg); err != nil {
		return nil, fmt.Errorf("failed to process config: %w", err)
	}
	return &cfg, nil
}
