package config

import (
	"log/slog"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	Port       int
	DBHost     string
	DBPort     int
	DBUser     string
	DBPassword string
	DBName     string
}

func LoadEnvVariables() (Config, error) {
	cfg := Config{}
	var err error

	err = godotenv.Load(".env")

	if err != nil {
		slog.Error("Error loading .env file", err)
	}

	cfg.Port, err = strconv.Atoi(os.Getenv("PORT"))
	if err != nil {
		slog.Error("Error loading PORT", err)
	}

	cfg.DBHost = os.Getenv("DB_HOST")

	cfg.DBPort, err = strconv.Atoi(os.Getenv("DB_PORT"))
	if err != nil {
		slog.Error("Error loading DB_PORT", err)
	}

	cfg.DBUser = os.Getenv("DB_USER")

	cfg.DBPassword = os.Getenv("DB_PASSWORD")

	cfg.DBName = os.Getenv("DB_NAME")

	return cfg, err
}
