package handler

import (
	"encoding/json"
	"log/slog"
	"net/http"
)

type AuthHandler struct {
	logger *slog.Logger
}

func NewAuthHandler(logger *slog.Logger) *AuthHandler {
	return &AuthHandler{
		logger: logger,
	}
}

type signUpRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// json.Decode vs json.Unmarshal
// https://stackoverflow.com/questions/21197239/decoding-json-using-json-unmarshal-vs-json-newdecoder-decode
func (h *AuthHandler) SignUp(w http.ResponseWriter, r *http.Request) {
	var req signUpRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		h.logger.Warn("signup: invalid body", "err", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
}

func (h *AuthHandler) SignIn(w http.ResponseWriter, r *http.Request) {
}

func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {

}
