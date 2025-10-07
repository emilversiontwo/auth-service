package main

import (
	"context"
	"database/sql"
	"log/slog"

	"github.com/emilversiontwo/auth-service/internal/config"
	"github.com/emilversiontwo/auth-service/internal/db"
	"github.com/emilversiontwo/auth-service/internal/model"
	"github.com/emilversiontwo/auth-service/internal/repository"
	"github.com/emilversiontwo/auth-service/pkg/logger"
	"github.com/gin-gonic/gin"
)

func main() {
	slog.SetDefault(logger.NewLogger())

	cfg, err := config.LoadEnvVariables()
	if err != nil {
		slog.Error("Config load failed", err)
		panic(err)
	}

	slog.Info("Config loaded")

	ctx := context.Background()

	dbCfg := &db.DBConfig{
		DBHost:     cfg.DBHost,
		DBPort:     cfg.DBPort,
		DBUser:     cfg.DBUser,
		DBPassword: cfg.DBPassword,
		DBName:     cfg.DBName,
	}

	dbConn, err := db.Connect(dbCfg)
	if err != nil {
		slog.Error("Connect to Database fail", err)
		panic(err)
	}
	defer func(dbConn *sql.DB) {
		err := dbConn.Close()
		if err != nil {
			slog.Error("Close Database fail", err)
		}
	}(dbConn)
	slog.Info("Database connected")

	userRepo := repository.NewUserRepo(dbConn)
	avatar := "fsdfasdfasdfsadf"
	user := model.User{
		Email:        "example@example.com",
		PasswordHash: "fsdfsdfasfasdfa23rwef23fsadf2f23",
		Name:         "example",
		AvatarURL:    &avatar,
		IsActive:     true,
	}

	_, _ = userRepo.Create(ctx, dbConn, &user)

	router := gin.Default()
	router.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "pong",
		})
	})
	router.Run()
}
