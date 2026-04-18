package config

import (
	"fmt"
	"os"
)

// Config keeps runtime settings for both server and worker binaries.
type Config struct {
	HTTPAddr    string
	RedisAddr   string
	PostgresDSN string
	GOWABaseURL string
	GOWAAPIKey  string
	QueueName   string
	LogLevel    string
}

func LoadFromEnv() Config {
	return Config{
		HTTPAddr:    getEnv("APP_HTTP_ADDR", ":8080"),
		RedisAddr:   getEnv("APP_REDIS_ADDR", "127.0.0.1:6379"),
		PostgresDSN: getEnv("APP_POSTGRES_DSN", "postgres://postgres:postgres@127.0.0.1:5432/bot?sslmode=disable"),
		GOWABaseURL: getEnv("APP_GOWA_BASE_URL", "http://127.0.0.1:3100"),
		GOWAAPIKey:  getEnv("APP_GOWA_API_KEY", "dev-key"),
		QueueName:   getEnv("APP_QUEUE_NAME", "default"),
		LogLevel:    getEnv("APP_LOG_LEVEL", "info"),
	}
}

func (c Config) Validate() error {
	if c.RedisAddr == "" {
		return fmt.Errorf("APP_REDIS_ADDR is required")
	}
	if c.PostgresDSN == "" {
		return fmt.Errorf("APP_POSTGRES_DSN is required")
	}
	if c.GOWABaseURL == "" {
		return fmt.Errorf("APP_GOWA_BASE_URL is required")
	}
	return nil
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
