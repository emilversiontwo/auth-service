package main

import (
	"database/sql"
	"log/slog"

	"github.com/emilversiontwo/auth-service/internal/config"
	"github.com/emilversiontwo/auth-service/internal/db"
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

	//userRepo := repository.NewUserRepo(dbConn)
	//avatar := "fsdfasdfsdfafasfefsdfeasdfsadf"
	//user := model.User{
	//	Email:        "exampjjjjle@examplsdsde.com",
	//	PasswordHash: "fsdfsdfasfassdfsdfa23rwef23fsadf2f23",
	//	Name:         "exampsdfsdfsdfle",
	//	AvatarURL:    &avatar,
	//	IsActive:     false,
	//}
	//
	//ctx, _ := context.WithTimeout(context.Background(), time.Second)
	//
	//userId, err := userRepo.Create(ctx, dbConn, &user)
	//slog.Info("Err", err)
	//slog.Info("ID", userId)
	//
	//tokenRepo := repository.NewTokenRepository(dbConn)
	//token := model.RefreshToken{
	//	TokenHash: "fdsfsdfsdfsdfdsfsdf",
	//	UserID:    userId,
	//	ExpiresAt: time.Time{},
	//	Revoked:   false,
	//	CreatedAt: time.Time{},
	//}
	//
	//ctx, _ = context.WithTimeout(context.Background(), time.Second)
	//
	//err = tokenRepo.SaveRefreshToken(ctx, &token)
	//slog.Info("Err", err)

	router := gin.Default()
	router.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "pong",
		})
	})
	router.Run()
}
