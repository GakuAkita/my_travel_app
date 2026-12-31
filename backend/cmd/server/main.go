package main

import (
	"context"
	"log/slog"
	"my_travel_backend/internal/handler"
	"my_travel_backend/internal/repository/postgres"
	"my_travel_backend/internal/service"
	"os"

	"github.com/gin-gonic/gin"
)

const portNumber = ":9080"

func newLogger() *slog.Logger {
	level := slog.LevelInfo
	if os.Getenv("LOG_LEVEL") == "debug" {
		level = slog.LevelDebug
	}
	logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: level}))
	slog.SetDefault(logger)
	return logger
}

const apiPrefix = "/travel/api"

func main() {
	logger := newLogger()

	dburl := os.Getenv("DATABASE_URL")
	if dburl == "" {
		logger.Error("DATABASE_URL must be defined.")
		os.Exit(1)
	}
	pool, err := postgres.Open(context.Background(), dburl)
	if err != nil {
		logger.Error("Failed to open postgres:", "err", err)
		os.Exit(1)
	}
	defer pool.Close()
	userRepo := postgres.NewUserRepository(pool)
	sessionRepo := postgres.NewSessionRepository(pool)
	authService := service.NewAuthService(userRepo, sessionRepo)
	authHandler := handler.NewAuthHandler(logger, authService)
	logger.Info("Start of main")

	router := gin.Default()
	{
		v1 := router.Group(apiPrefix + "/v1")
		v1.POST("/signup", authHandler.SignUp)
		v1.POST("/signin", authHandler.SignIn)
		v1.GET("/me", authHandler.Me)
		v1.POST("/signout", authHandler.SignOut)
	}

	// if v2 is available in the future,
	// {
	// 	v2 := router.Group(apiPrefix + "/v2")
	// }

	logger.Info("Server is running on port", "port", portNumber)
	err = router.Run(portNumber)
	if err != nil {
		logger.Error("Failed to start server", "error", err)
	}
}
