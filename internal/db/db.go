package db

import (
	"database/sql"
	"fmt"
	"log/slog"

	_ "github.com/jackc/pgx/v5/stdlib"
)

type DBConfig struct {
	DBHost     string
	DBPort     int
	DBUser     string
	DBPassword string
	DBName     string
}

func (cfg *DBConfig) getDbURL() string {
	return fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=disable", cfg.DBUser, cfg.DBPassword, cfg.DBHost, cfg.DBPort, cfg.DBName)
}

func Connect(cfg *DBConfig) (*sql.DB, error) {
	db, err := sql.Open("pgx", cfg.getDbURL())
	if err != nil {
		slog.Error("An error occurred while connecting to the database", err)
		return nil, err
	}

	if err := db.Ping(); err != nil {
		_ = db.Close()
		slog.Error("An error occurred while pinging the database", err)
		return nil, err
	}
	return db, nil
}
