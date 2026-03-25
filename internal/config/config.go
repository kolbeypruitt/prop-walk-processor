package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

type Config struct {
	// Supabase
	SupabaseURL        string
	SupabaseServiceKey string
	DatabaseURL        string

	// Processing
	WorkerCount      int
	PollInterval     time.Duration
	WebPQuality      int
	ThumbnailWidth   int
	ThumbnailQuality int

	// Server
	Port          string
	WebhookSecret string

	// Observability
	LogLevel string
}

func Load() (*Config, error) {
	cfg := &Config{
		SupabaseURL:        os.Getenv("SUPABASE_URL"),
		SupabaseServiceKey: os.Getenv("SUPABASE_SERVICE_KEY"),
		DatabaseURL:        os.Getenv("SUPABASE_DB_URL"),
		Port:               envOrDefault("PORT", "8080"),
		WebhookSecret:      os.Getenv("WEBHOOK_SECRET"),
		LogLevel:           envOrDefault("LOG_LEVEL", "info"),
	}

	if cfg.SupabaseURL == "" {
		return nil, fmt.Errorf("SUPABASE_URL is required")
	}
	if cfg.SupabaseServiceKey == "" {
		return nil, fmt.Errorf("SUPABASE_SERVICE_KEY is required")
	}
	if cfg.DatabaseURL == "" {
		return nil, fmt.Errorf("SUPABASE_DB_URL is required")
	}

	var err error

	cfg.WorkerCount, err = envIntOrDefault("WORKER_COUNT", 4)
	if err != nil {
		return nil, fmt.Errorf("invalid WORKER_COUNT: %w", err)
	}

	pollStr := envOrDefault("POLL_INTERVAL", "5s")
	cfg.PollInterval, err = time.ParseDuration(pollStr)
	if err != nil {
		return nil, fmt.Errorf("invalid POLL_INTERVAL: %w", err)
	}

	cfg.WebPQuality, err = envIntOrDefault("WEBP_QUALITY", 80)
	if err != nil {
		return nil, fmt.Errorf("invalid WEBP_QUALITY: %w", err)
	}

	cfg.ThumbnailWidth, err = envIntOrDefault("THUMBNAIL_WIDTH", 400)
	if err != nil {
		return nil, fmt.Errorf("invalid THUMBNAIL_WIDTH: %w", err)
	}

	cfg.ThumbnailQuality, err = envIntOrDefault("THUMBNAIL_QUALITY", 75)
	if err != nil {
		return nil, fmt.Errorf("invalid THUMBNAIL_QUALITY: %w", err)
	}

	return cfg, nil
}

func envOrDefault(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func envIntOrDefault(key string, fallback int) (int, error) {
	v := os.Getenv(key)
	if v == "" {
		return fallback, nil
	}
	return strconv.Atoi(v)
}
