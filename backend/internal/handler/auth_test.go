package handler

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func testAuthHandler() *AuthHandler {
	logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelDebug}))
	h := NewAuthHandler(logger)
	return h
}

func TestSignUp_InvalidRequest(t *testing.T) {
	h := testAuthHandler()

	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{json unable to decode`))
	rec := httptest.NewRecorder()
	h.SignUp(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
}
