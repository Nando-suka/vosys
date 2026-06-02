package config

import (
	"os"
	"strconv"
	"time"
)

// Config holds application settings loaded from environment variables.
type Config struct {
	Port               string
	DBDSN              string
	GinMode            string
	JWTSecret          string
	AccessTokenExpiry  time.Duration
	RefreshTokenExpiry time.Duration
	RateLimit          int
	RateLimitWindow    time.Duration
	AuthEnabled        bool
	AdminEmail         string
	AdminPassword      string
	BootstrapAdmin     bool
}

// Load reads configuration from environment variables with sensible defaults.
func Load() *Config {
	rateLimit, _ := strconv.Atoi(getEnv("RATE_LIMIT", "100"))
	windowSec, _ := strconv.Atoi(getEnv("RATE_LIMIT_WINDOW_SEC", "60"))
	accessTokenMinutes, _ := strconv.Atoi(getEnv("ACCESS_TOKEN_EXPIRY_MINUTES", "15"))
	refreshTokenHours, _ := strconv.Atoi(getEnv("REFRESH_TOKEN_EXPIRY_HOURS", "168"))

	return &Config{
		Port:            getEnv("PORT", "8080"),
		DBDSN:           os.Getenv("DB_DSN"),
		GinMode:         getEnv("GIN_MODE", "debug"),
		JWTSecret:          getEnv("JWT_SECRET", "dev-secret-change-in-production"),
		AccessTokenExpiry:  time.Duration(accessTokenMinutes) * time.Minute,
		RefreshTokenExpiry: time.Duration(refreshTokenHours) * time.Hour,
		RateLimit:          rateLimit,
		RateLimitWindow:    time.Duration(windowSec) * time.Second,
		AuthEnabled:        getEnv("AUTH_ENABLED", "false") == "true",
		AdminEmail:         getEnv("ADMIN_EMAIL", "admin@voting.local"),
		AdminPassword:      getEnv("ADMIN_PASSWORD", "admin123"),
		BootstrapAdmin:     getEnv("BOOTSTRAP_ADMIN", "true") == "true",
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
