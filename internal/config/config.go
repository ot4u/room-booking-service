package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

type Config struct {
	HTTPAddr           string
	DatabaseURL        string
	JWTSecret          string
	JWTTTL             time.Duration
	LogLevel           string
	SlotGenerationDays int
}

const (
	seed = true
	dev  = false
)

func LoadSeed() (Config, error) {
	return load(seed)
}

func Load() (Config, error) {
	return load(dev)
}

func load(mode bool) (Config, error) {
	httpAddr := getEnv("SERVER_ADDR", "")
	if httpAddr == "" {
		httpAddr = ":" + getEnv("SERVER_PORT", "8080")
	}

	cfg := Config{
		HTTPAddr:           httpAddr,
		DatabaseURL:        os.Getenv("DATABASE_URL"),
		JWTSecret:          os.Getenv("JWT_SECRET"),
		JWTTTL:             24 * time.Hour,
		LogLevel:           getEnv("LOG_LEVEL", "info"),
		SlotGenerationDays: 90,
	}

	if v := os.Getenv("JWT_TTL"); v != "" {
		d, err := time.ParseDuration(v)
		if err != nil {
			return Config{}, fmt.Errorf("JWT_TTL: %w", err)
		}
		cfg.JWTTTL = d
	}

	if v := os.Getenv("SLOT_GENERATION_DAYS"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil {
			return Config{}, fmt.Errorf("SLOT_GENERATION_DAYS: %w", err)
		}
		cfg.SlotGenerationDays = n
	}

	if cfg.DatabaseURL == "" {
		cfg.DatabaseURL = fmt.Sprintf(
			"postgres://%s:%s@%s:%s/%s?sslmode=disable",
			getEnv("DB_USER", "postgres"),
			getEnv("DB_PASSWORD", "password"),
			getEnv("DB_HOST", "localhost"),
			getEnv("DB_PORT", "5432"),
			getEnv("DB_NAME", "room_booking"),
		)
	}

	if !mode && cfg.JWTSecret == "" {
		return Config{}, fmt.Errorf("JWT_SECRET is required")
	}

	return cfg, nil
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
