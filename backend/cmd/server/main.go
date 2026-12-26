package main

import (
	"log/slog"
	"my_travel_backend/internal/handler"
	"net/http"
	"os"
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

const apiPrefix = "/travel/api/v1"

func main() {
	mux := http.NewServeMux()
	logger := newLogger()
	authHandler := handler.NewAuthHandler(logger)

	logger.Info("Start of main")
	mux.Handle("POST "+apiPrefix+"/signup", http.HandlerFunc(authHandler.SignUp))
	mux.Handle("POST "+apiPrefix+"/signin", http.HandlerFunc(authHandler.SignIn))
	mux.Handle("GET "+apiPrefix+"/me", http.HandlerFunc(authHandler.Me))

	logger.Info("Server is running on port", "port", portNumber)
	err := http.ListenAndServe(portNumber, mux)
	if err != nil {
		logger.Error("Failed to start server", "error", err)
	}
}
