package db

import (
	"database/sql"
	"fmt"

	"github.com/yourorg/bot-platform-template/internal/platform/config"
)

func Open(cfg config.Config) (*sql.DB, error) {
	switch cfg.DBBackend {
	case "postgres":
		return NewPostgres(cfg.PostgresDSN)
	case "sqlite":
		return NewSQLite(cfg.SQLitePath)
	default:
		return nil, fmt.Errorf("unsupported db backend: %s", cfg.DBBackend)
	}
}
