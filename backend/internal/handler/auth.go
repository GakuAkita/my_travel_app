package handler

import (
	"encoding/json"
	"log/slog"
	"my_travel_backend/internal/model"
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

// signInResponse has the user's fields at the top level. Token is empty for web
// clients, which get it as a cookie instead.
type signInResponse struct {
	*model.User
	Token string `json:"token,omitempty"`
}

const sessionCookie = "session"

func isWeb(r *http.Request) bool {
	return r.Header.Get("X-Client") == "web"
}

// setSessionCookie is HttpOnly so that scripts on the page can't read the token.
func setSessionCookie(w http.ResponseWriter, token string) {
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    token,
		Path:     "/",
		MaxAge:   int(service.SessionDuration.Seconds()),
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
	})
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

	user, token, err := h.authService.SignIn(c.Request.Context(), req.Email, req.Password)
	if err != nil {
		respondError(c, h.logger, err)
		return
	}

	web := isWeb(c.Request)
	h.logger.Info("Signin: success", "user_id", user.ID, "web", web)

	res := signInResponse{User: user}
	if web {
		setSessionCookie(c.Writer, token)
	} else {
		res.Token = token
	}
	c.JSON(http.StatusOK, res)
}

func (h *AuthHandler) Me(c *gin.Context) {
}
