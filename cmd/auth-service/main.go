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
	//	Email:        "example@examplsdsde.com",
	//	PasswordHash: "fsdfsdfasfassdfsdfa23rwef23fsadf2f23",
	//	Name:         "exampsdfsdfsdfle",
	//	AvatarURL:    &avatar,
	//	IsActive:     false,
	//}
	//
	//ctx, _ := context.WithTimeout(context.Background(), time.Second)
	//
	//err = userRepo.Delete(ctx, dbConn, "7b20eebe-b284-43a4-9e1c-be103a115241")
	//slog.Info("Err", err)

	router := gin.Default()
	router.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "pong",
		})
	})
	router.Run()
}
