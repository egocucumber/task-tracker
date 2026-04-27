package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	Port        string
	PostgresURL string
	JWTSecret   string
	JWTExpiry   time.Duration
}

func Load() Config {
	expHours, _ := strconv.Atoi(getEnv("JWT_EXPIRY_HOURS", "24"))
	return Config{
		Port:        getEnv("PORT", "8080"),
		PostgresURL: getEnv("POSTGRES_URL", "postgres://postgres:postgres@localhost:5432/tasktracker?sslmode=disable"),
		JWTSecret:   getEnv("JWT_SECRET", "change-me-in-production"),
		JWTExpiry:   time.Duration(expHours) * time.Hour,
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
