package config

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

// Config menyimpan semua konfigurasi aplikasi dari environment variables.
type Config struct {
	App     AppConfig
	DB      DBConfig
	JWT     JWTConfig
	Storage StorageConfig
	Mail    MailConfig
	Limit   RateLimitConfig
	Logger  LoggerConfig

	TrashRetentionDays int
}

type AppConfig struct {
	Env         string
	Name        string
	Port        string
	URL         string
	FrontendURL string
}

type DBConfig struct {
	Host            string
	Port            string
	User            string
	Password        string
	Name            string
	SSLMode         string
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
}

// DSN mengembalikan connection string PostgreSQL.
func (d DBConfig) DSN() string {
	return fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=%s",
		d.User, d.Password, d.Host, d.Port, d.Name, d.SSLMode,
	)
}

type JWTConfig struct {
	Secret        string
	AccessExpiry  time.Duration
	RefreshExpiry time.Duration
}

type StorageConfig struct {
	Path             string
	MaxFileSize      int64
	DefaultUserQuota int64
}

type MailConfig struct {
	SendGridAPIKey string
	FromEmail      string
	FromName       string
}

type RateLimitConfig struct {
	General int
	Auth    int
}

type LoggerConfig struct {
	Level  string
	Format string
}

// Load membaca .env dan environment variables, mengembalikan Config.
// Jika .env tidak ada, akan tetap lanjut (untuk environment seperti production).
func Load() (*Config, error) {
	_ = godotenv.Load()

	cfg := &Config{
		App: AppConfig{
			Env:         getEnv("APP_ENV", "development"),
			Name:        getEnv("APP_NAME", "RootBox"),
			Port:        getEnv("APP_PORT", "8080"),
			URL:         getEnv("APP_URL", "http://localhost:8080"),
			FrontendURL: getEnv("FRONTEND_URL", "http://localhost:3000"),
		},
		DB: DBConfig{
			Host:            getEnv("DB_HOST", "localhost"),
			Port:            getEnv("DB_PORT", "5432"),
			User:            mustGetEnv("DB_USER"),
			Password:        mustGetEnv("DB_PASSWORD"),
			Name:            mustGetEnv("DB_NAME"),
			SSLMode:         getEnv("DB_SSLMODE", "disable"),
			MaxOpenConns:    getEnvInt("DB_MAX_OPEN_CONNS", 25),
			MaxIdleConns:    getEnvInt("DB_MAX_IDLE_CONNS", 5),
			ConnMaxLifetime: getEnvDuration("DB_CONN_MAX_LIFETIME", 5*time.Minute),
		},
		JWT: JWTConfig{
			Secret:        getEnv("JWT_SECRET", ""),
			AccessExpiry:  getEnvDuration("JWT_ACCESS_EXPIRY", 15*time.Minute),
			RefreshExpiry: getEnvDuration("JWT_REFRESH_EXPIRY", 7*24*time.Hour),
		},
		Storage: StorageConfig{
			Path:             getEnv("STORAGE_PATH", "./storage"),
			MaxFileSize:      getEnvInt64("MAX_FILE_SIZE", 2147483648),
			DefaultUserQuota: getEnvInt64("DEFAULT_USER_QUOTA", 5368709120),
		},
		Mail: MailConfig{
			SendGridAPIKey: getEnv("SENDGRID_API_KEY", ""),
			FromEmail:      getEnv("MAIL_FROM_EMAIL", "noreply@rootbox.local"),
			FromName:       getEnv("MAIL_FROM_NAME", "RootBox"),
		},
		Limit: RateLimitConfig{
			General: getEnvInt("RATE_LIMIT_GENERAL", 100),
			Auth:    getEnvInt("RATE_LIMIT_AUTH", 5),
		},
		Logger: LoggerConfig{
			Level:  getEnv("LOG_LEVEL", "info"),
			Format: getEnv("LOG_FORMAT", "json"),
		},
		TrashRetentionDays: getEnvInt("TRASH_RETENTION_DAYS", 30),
	}

	return cfg, nil
}

// IsDevelopment mengembalikan true jika app dalam mode development.
func (c *Config) IsDevelopment() bool {
	return c.App.Env == "development"
}

// IsProduction mengembalikan true jika app dalam mode production.
func (c *Config) IsProduction() bool {
	return c.App.Env == "production"
}

// getEnv membaca env variable dengan default fallback.
func getEnv(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return fallback
}

// mustGetEnv panic jika env variable tidak diset (untuk required vars).
func mustGetEnv(key string) string {
	v, ok := os.LookupEnv(key)
	if !ok || v == "" {
		panic(fmt.Sprintf("required environment variable %s is not set", key))
	}
	return v
}

func getEnvInt(key string, fallback int) int {
	v := getEnv(key, "")
	if v == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(v)
	if err != nil {
		return fallback
	}
	return parsed
}

func getEnvInt64(key string, fallback int64) int64 {
	v := getEnv(key, "")
	if v == "" {
		return fallback
	}
	parsed, err := strconv.ParseInt(v, 10, 64)
	if err != nil {
		return fallback
	}
	return parsed
}

func getEnvDuration(key string, fallback time.Duration) time.Duration {
	v := getEnv(key, "")
	if v == "" {
		return fallback
	}
	parsed, err := time.ParseDuration(v)
	if err != nil {
		return fallback
	}
	return parsed
}
