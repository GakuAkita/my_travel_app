package main

import (
	"log/slog"
	"my_travel_backend/internal/handler"
	"net/http"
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

func endpoint(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{})
}
func main() {
	logger := newLogger()
	authHandler := handler.NewAuthHandler(logger)
	logger.Info("Start of main")

	router := gin.Default()
	{
		v1 := router.Group(apiPrefix + "/v1")
		v1.POST("/signup", endpoint)
	}

	// v1
	apiV1 := group.Mount("/travel/api/v1")
	apiV1.HandleFunc(handler.Post("/signup", authHandler.SignUp))
	apiV1.HandleFunc(handler.Post("/signin", authHandler.SignIn))
	apiV1.HandleFunc(handler.Get("/me", authHandler.Me))

	// if v2 is available in the future,
	// apiV2 := group.Mount("/travel/api/v2")

	logger.Info("Server is running on port", "port", portNumber)
	err := http.ListenAndServe(portNumber, group)
	if err != nil {
		logger.Error("Failed to start server", "error", err)
	}
}
