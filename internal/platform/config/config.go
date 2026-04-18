package config

import (
	"fmt"
	"os"
)

// Config keeps runtime settings for both server and worker binaries.
type Config struct {
	HTTPAddr     string
	RedisAddr    string
	DBBackend    string
	PostgresDSN  string
	SQLitePath   string
	GOWABaseURL  string
	GOWAAPIKey   string
	GOWAUsername string
	GOWAPassword string
	GOWAMsgPath  string
	GOWAFilePath string
	QueueName    string
	LogLevel     string
}

func LoadFromEnv() Config {
	return Config{
		HTTPAddr:     getEnv("APP_HTTP_ADDR", ":8080"),
		RedisAddr:    getEnv("APP_REDIS_ADDR", "127.0.0.1:6379"),
		DBBackend:    getEnv("APP_DB_BACKEND", "postgres"),
		PostgresDSN:  getEnv("APP_POSTGRES_DSN", "postgres://postgres:postgres@127.0.0.1:5432/bot?sslmode=disable"),
		SQLitePath:   getEnv("APP_SQLITE_PATH", "./data/bot.db"),
		GOWABaseURL:  getEnv("APP_GOWA_BASE_URL", "http://127.0.0.1:3100"),
		GOWAAPIKey:   getEnv("APP_GOWA_API_KEY", "dev-key"),
		GOWAUsername: getEnv("APP_GOWA_USERNAME", ""),
		GOWAPassword: getEnv("APP_GOWA_PASSWORD", ""),
		GOWAMsgPath:  getEnv("APP_GOWA_SEND_MESSAGE_PATH", "/send/message"),
		GOWAFilePath: getEnv("APP_GOWA_SEND_FILE_PATH", "/send/file"),
		QueueName:    getEnv("APP_QUEUE_NAME", "default"),
		LogLevel:     getEnv("APP_LOG_LEVEL", "info"),
	}
}

func (c Config) Validate() error {
	if c.RedisAddr == "" {
		return fmt.Errorf("APP_REDIS_ADDR is required")
	}
	switch c.DBBackend {
	case "postgres":
		if c.PostgresDSN == "" {
			return fmt.Errorf("APP_POSTGRES_DSN is required for postgres backend")
		}
	case "sqlite":
		if c.SQLitePath == "" {
			return fmt.Errorf("APP_SQLITE_PATH is required for sqlite backend")
		}
	default:
		return fmt.Errorf("APP_DB_BACKEND must be postgres or sqlite")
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
