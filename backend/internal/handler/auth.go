package handler

import (
	"encoding/json"
	"log/slog"
	"my_travel_backend/internal/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	logger      *slog.Logger
	authService *service.AuthService
}

func NewAuthHandler(logger *slog.Logger, authService *service.AuthService) *AuthHandler {
	return &AuthHandler{
		logger:      logger,
		authService: authService,
	}
}

type signUpRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type signInRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

const sessionCookie = "session"

func isWeb(r *http.Request) bool {
	return r.Header.Get("X-Client") == "web"
}

// json.Decode vs json.Unmarshal
// https://stackoverflow.com/questions/21197239/decoding-json-using-json-unmarshal-vs-json-newdecoder-decode
func (h *AuthHandler) SignUp(c *gin.Context) {
	var req signUpRequest
	err := json.NewDecoder(c.Request.Body).Decode(&req)
	if err != nil {
		h.logger.Warn("signup: invalid body", "err", err)
		respondMessage(c, http.StatusBadRequest, "invalid body")
		return
	}

	user, err := h.authService.SignUp(c.Request.Context(), req.Email, req.Password)
	if err != nil {
		respondError(c, h.logger, err)
		return
	}
	c.JSON(http.StatusCreated, user)
}

func (h *AuthHandler) SignIn(c *gin.Context) {
	var req signInRequest
	err := json.NewDecoder(c.Request.Body).Decode(&req)
	if err != nil {
		h.logger.Warn("signin: invalid body", "err", err)
		respondMessage(c, http.StatusBadRequest, "invalid body")
		return
	}

	user, err := h.authService.SignIn(c.Request.Context(), req.Email, req.Password)
	if err != nil {
		respondError(c, h.logger, err)
		return
	}

	h.logger.Info("Signin: success", "user_id", user.ID, "web", isWeb(c.Request))
	c.JSON(http.StatusOK, user)
}

func (h *AuthHandler) Me(c *gin.Context) {
}
