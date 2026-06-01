package config

import (
	"os"
	"strconv"
	"time"
)

// Config holds application settings loaded from environment variables.
type Config struct {
	Port           string
	DBDSN          string
	GinMode        string
	JWTSecret      string
	JWTExpiry      time.Duration
	RateLimit      int
	RateLimitWindow time.Duration
	AuthEnabled     bool
	AdminEmail      string
	AdminPassword   string
}

// Load reads configuration from environment variables with sensible defaults.
func Load() *Config {
	rateLimit, _ := strconv.Atoi(getEnv("RATE_LIMIT", "100"))
	windowSec, _ := strconv.Atoi(getEnv("RATE_LIMIT_WINDOW_SEC", "60"))
	jwtExpiryHours, _ := strconv.Atoi(getEnv("JWT_EXPIRY_HOURS", "24"))

	return &Config{
		Port:            getEnv("PORT", "8080"),
		DBDSN:           os.Getenv("DB_DSN"),
		GinMode:         getEnv("GIN_MODE", "debug"),
		JWTSecret:       getEnv("JWT_SECRET", "dev-secret-change-in-production"),
		JWTExpiry:       time.Duration(jwtExpiryHours) * time.Hour,
		RateLimit:       rateLimit,
		RateLimitWindow: time.Duration(windowSec) * time.Second,
		AuthEnabled:   getEnv("AUTH_ENABLED", "false") == "true",
		AdminEmail:    getEnv("ADMIN_EMAIL", "admin@voting.local"),
		AdminPassword: getEnv("ADMIN_PASSWORD", "admin123"),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
