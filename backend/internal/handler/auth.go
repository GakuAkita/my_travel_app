package handler

import (
	"encoding/json"
	"log/slog"
	"my_travel_backend/internal/model"
	"my_travel_backend/internal/service"
	"net/http"
	"strings"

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

type SignUpRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type SignInRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// SignInResponse has the user's fields at the top level. Token is empty for web
// clients, which get it as a cookie instead.
type SignInResponse struct {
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

func clearSessionCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
	})
}

// json.Decode vs json.Unmarshal
// https://stackoverflow.com/questions/21197239/decoding-json-using-json-unmarshal-vs-json-newdecoder-decode
func (h *AuthHandler) SignUp(c *gin.Context) {
	var req SignUpRequest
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
	var req SignInRequest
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

	res := SignInResponse{User: user}
	if web {
		setSessionCookie(c.Writer, token)
	} else {
		res.Token = token
	}
	c.JSON(http.StatusOK, res)
}

func readSessionToken(r *http.Request) string {
	if isWeb(r) {
		cookie, err := r.Cookie(sessionCookie)
		if err != nil {
			return ""
		}
		return cookie.Value
	} else {
		token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if !ok {
			return ""
		}
		return token
	}
}

func (h *AuthHandler) Me(c *gin.Context) {
	// using Header to pass token is simple and "standard"
	token := readSessionToken(c.Request)
	user, err := h.authService.Me(c.Request.Context(), token)
	if err != nil {
		respondError(c, h.logger, err)
		return
	}
	if isWeb(c.Request) {
		// Ask again to extend the session expiration date.
		setSessionCookie(c.Writer, token)
	}
	c.JSON(http.StatusOK, user)
}

func (h *AuthHandler) SignOut(c *gin.Context) {
	token := readSessionToken(c.Request)
	err := h.authService.SignOut(c.Request.Context(), token)
	if err != nil {
		respondError(c, h.logger, err)
		return
	}
	if isWeb(c.Request) {
		clearSessionCookie(c.Writer)
	}
	c.Status(http.StatusNoContent)
}
