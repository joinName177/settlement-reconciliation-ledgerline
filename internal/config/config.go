package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	HTTPAddr           string
	ReconciliationTick time.Duration
	ToleranceCents     int64
	Environment        string
}

func Load() Config {
	return Config{
		HTTPAddr:           envOr("SETTLEMENT_HTTP_ADDR", ":8080"),
		ReconciliationTick: durationOr("SETTLEMENT_RECONCILIATION_TICK", 30*time.Second),
		ToleranceCents:     int64Or("SETTLEMENT_TOLERANCE_CENTS", 100),
		Environment:        envOr("SETTLEMENT_ENV", "local"),
	}
}

func envOr(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func durationOr(key string, fallback time.Duration) time.Duration {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	parsed, err := time.ParseDuration(value)
	if err != nil {
		return fallback
	}
	return parsed
}

func int64Or(key string, fallback int64) int64 {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	parsed, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return fallback
	}
	return parsed
}
