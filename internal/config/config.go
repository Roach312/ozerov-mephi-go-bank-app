package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

// Config holds all runtime configuration loaded from environment variables.
type Config struct {
	Port           string
	LogLevel       string
	MigrationsPath string

	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
	DBSSLMode  string

	JWTSecret string
	JWTTTL    time.Duration

	HMACSecret string

	PGPKeyPath string

	SMTPHost string
	SMTPPort int
	SMTPUser string
	SMTPPass string
	SMTPFrom string

	CBRMargin      float64
	CBRDefaultRate float64

	SchedulerInterval time.Duration

	OverduePenaltyRate float64
	MaxForecastDays    int
}

// Load reads configuration from the environment, applying sensible defaults so
// the service can boot without any external configuration.
func Load() *Config {
	return &Config{
		Port:           getEnv("PORT", "8080"),
		LogLevel:       getEnv("LOG_LEVEL", "info"),
		MigrationsPath: getEnv("MIGRATIONS_PATH", "./migrations/001_init.sql"),

		DBHost:     getEnv("DB_HOST", "localhost"),
		DBPort:     getEnv("DB_PORT", "5432"),
		DBUser:     getEnv("DB_USER", "bank"),
		DBPassword: getEnv("DB_PASSWORD", "bankpass"),
		DBName:     getEnv("DB_NAME", "bankdb"),
		DBSSLMode:  getEnv("DB_SSLMODE", "disable"),

		JWTSecret: getEnv("JWT_SECRET", "super-secret-change-me"),
		JWTTTL:    24 * time.Hour,

		HMACSecret: getEnv("HMAC_SECRET", "hmac-secret-change-me"),

		PGPKeyPath: getEnv("PGP_KEY_PATH", "./keys/card_key.asc"),

		SMTPHost: getEnv("SMTP_HOST", ""),
		SMTPPort: getEnvInt("SMTP_PORT", 587),
		SMTPUser: getEnv("SMTP_USER", ""),
		SMTPPass: getEnv("SMTP_PASS", ""),
		SMTPFrom: getEnv("SMTP_FROM", "noreply@bank.local"),

		CBRMargin:      getEnvFloat("CBR_MARGIN", 5),
		CBRDefaultRate: getEnvFloat("CBR_DEFAULT_RATE", 16),

		SchedulerInterval: time.Duration(getEnvInt("SCHEDULER_INTERVAL_HOURS", 12)) * time.Hour,

		OverduePenaltyRate: getEnvFloat("OVERDUE_PENALTY_RATE", 0.10),
		MaxForecastDays:    getEnvInt("MAX_FORECAST_DAYS", 365),
	}
}

// DSN builds the PostgreSQL connection string for lib/pq.
func (c *Config) DSN() string {
	return fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		c.DBHost, c.DBPort, c.DBUser, c.DBPassword, c.DBName, c.DBSSLMode,
	)
}

// SMTPConfigured reports whether enough SMTP settings are present to actually
// dispatch email. When false, the email service falls back to console logging.
func (c *Config) SMTPConfigured() bool {
	return c.SMTPHost != "" && c.SMTPUser != "" && c.SMTPPass != ""
}

func getEnv(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return fallback
}

func getEnvFloat(key string, fallback float64) float64 {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			return f
		}
	}
	return fallback
}
