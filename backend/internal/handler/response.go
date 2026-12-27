package handler

import (
	"errors"
	"log/slog"
	"my_travel_backend/internal/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

func respondMessage(c *gin.Context, status int, message string) {
	c.JSON(status, gin.H{"message": message})
}

func respondError(c *gin.Context, logger *slog.Logger, err error) {
	var appErr *service.AppError
	if !errors.As(err, &appErr) {
		// Expected errors are returned as AppError. These are the rest of the cases.
		logger.Error("Unexpected error", "path", c.FullPath(), "err", err)
		respondMessage(c, http.StatusInternalServerError, "internal server error")
		return
	}

	status := http.StatusInternalServerError
	switch appErr.Kind {
	case service.KindInvalid:
		status = http.StatusBadRequest
	case service.KindUnauthorized:
		status = http.StatusUnauthorized
	case service.KindConflict:
		status = http.StatusConflict
	}
	logger.Warn("request failed", "path", c.FullPath(), "err", err)
	respondMessage(c, status, appErr.Message)
}
