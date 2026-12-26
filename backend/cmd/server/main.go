package main

import (
	"log"
	"log/slog"
	"net/http"
	"os"
)

const portNumber = ":8081"

func newLogger() *slog.Logger {
	level := slog.LevelInfo
	if os.Getenv("LOG_LEVEL") == "debug" {
		level = slog.LevelDebug
	}
	logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: level}))
	slog.SetDefault(logger)
	return logger
}

func main() {

	mux := http.NewServeMux()
	logger := newLogger()

	logger.Info("Start of main")
	mux.Handle("GET /me", http.HandlerFunc(sampleHandler))

	logger.Info("Server is running on port", "port", portNumber)
	err := http.ListenAndServe(portNumber, mux)
	if err != nil {
		logger.Error("Failed to start server", "error", err)
	}
}

func sampleHandler(w http.ResponseWriter, r *http.Request) {
	log.Println("Sample handler called.")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Hello, World!"))
}
