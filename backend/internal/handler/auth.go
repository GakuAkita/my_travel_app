package handler

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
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

const minPasswordLen = 8
const maxPasswordLen = 72

// json.Decode vs json.Unmarshal
// https://stackoverflow.com/questions/21197239/decoding-json-using-json-unmarshal-vs-json-newdecoder-decode
func (h *AuthHandler) SignUp(c *gin.Context) {
	var req signUpRequest
	err := json.NewDecoder(c.Request.Body).Decode(&req)
	if err != nil {
		h.logger.Warn("signup: invalid body", "err", err)
		c.JSON(http.StatusBadRequest, gin.H{"message": "invalid body"})
		return
	}

	req.Email = strings.TrimSpace(req.Email)
	if req.Email == "" || req.Password == "" {
		h.logger.Warn("signup: validation failed", "reason", "missing email or password")
		http.Error(w, "Email and password are required", http.StatusBadRequest)
		return
	}

	email := strings.ToLower(strings.TrimSpace(req.Email))
	if len(email) > 254 || !validateEmail(email) {
		h.logger.Warn("signup: validation failed", "reason", "invalid email")
		http.Error(w, "Invalid email", http.StatusBadRequest)
		return
	}

	if len(req.Password) < minPasswordLen || len(req.Password) > maxPasswordLen {
		h.logger.Warn("signup: validation failed", "reason", "bad password length")
		http.Error(w, "Password must be 8-72 characters", http.StatusBadRequest)
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		h.logger.Error("signup: hash password", "err", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
}

func (h *AuthHandler) SignIn(w http.ResponseWriter, r *http.Request) {
}

func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {

}
