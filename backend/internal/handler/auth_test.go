package handler

import (
	"encoding/json"
	"errors"
	"log/slog"
	"my_travel_backend/internal/model"
	"my_travel_backend/internal/repository"
	"my_travel_backend/internal/repository/repositorytest"
	"my_travel_backend/internal/service"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

func newTestAuthHandler(userRepo repository.IUserRepository, sessionRepo repository.ISessionRepository) *AuthHandler {
	return NewAuthHandler(slog.New(slog.DiscardHandler), service.NewAuthService(userRepo, sessionRepo))
}

// post calls h with a JSON body and returns the recorded response.
func post(h gin.HandlerFunc, body string) *httptest.ResponseRecorder {
	return postAs(h, "", body)
}

// postAs is post with the X-Client header set to client.
func postAs(h gin.HandlerFunc, client, body string) *httptest.ResponseRecorder {
	gin.SetMode(gin.TestMode)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
	c.Request.Header.Set("X-Client", client)
	h(c)
	return rec
}

func decodeBody(t *testing.T, rec *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("response is not a single JSON object: %v, body: %s", err, rec.Body)
	}
	return body
}

func TestSignUp_InvalidRequest(t *testing.T) {
	h := newTestAuthHandler(&repositorytest.FakeUserRepository{}, &repositorytest.FakeSessionRepository{})

	rec := post(h.SignUp, `{json unable to decode`)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
}

func TestSignIn_Success(t *testing.T) {
	const password = "password1"
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	h := newTestAuthHandler(&repositorytest.FakeUserRepository{
		User: &model.User{ID: "user-id", Email: "a@example.com", HashedPassword: string(hash)},
	}, &repositorytest.FakeSessionRepository{})

	rec := post(h.SignIn, `{"email":"a@example.com","password":"password1"}`)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d, body: %s", rec.Code, http.StatusOK, rec.Body)
	}
	body := decodeBody(t, rec)
	if body["user_id"] != "user-id" || body["email"] != "a@example.com" {
		t.Errorf("unexpected body: %v", body)
	}
	if strings.Contains(rec.Body.String(), string(hash)) {
		t.Error("response contains the password hash")
	}
	if token, _ := body["token"].(string); token == "" {
		t.Error("response has no token")
	}
	if cookies := rec.Result().Cookies(); len(cookies) != 0 {
		t.Errorf("cookies = %v, want none for a non-web client", cookies)
	}
}

func TestSignIn_WebGetsCookie(t *testing.T) {
	hash, err := bcrypt.GenerateFromPassword([]byte("password1"), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	h := newTestAuthHandler(&repositorytest.FakeUserRepository{
		User: &model.User{ID: "user-id", Email: "a@example.com", HashedPassword: string(hash)},
	}, &repositorytest.FakeSessionRepository{})

	rec := postAs(h.SignIn, "web", `{"email":"a@example.com","password":"password1"}`)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d, body: %s", rec.Code, http.StatusOK, rec.Body)
	}
	if _, ok := decodeBody(t, rec)["token"]; ok {
		t.Error("response body contains the token, want it only in the cookie")
	}
	cookies := rec.Result().Cookies()
	if len(cookies) != 1 {
		t.Fatalf("got %d cookies, want 1", len(cookies))
	}
	c := cookies[0]
	if c.Name != sessionCookie || c.Value == "" {
		t.Errorf("cookie = %v, want a non-empty %q cookie", c, sessionCookie)
	}
	if !c.HttpOnly || !c.Secure {
		t.Errorf("cookie = %v, want HttpOnly and Secure", c)
	}
	if want := int(service.SessionDuration.Seconds()); c.MaxAge != want {
		t.Errorf("MaxAge = %d, want %d", c.MaxAge, want)
	}
}

func TestSignIn_Error(t *testing.T) {
	hash, err := bcrypt.GenerateFromPassword([]byte("password1"), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	stored := &model.User{ID: "user-id", Email: "a@example.com", HashedPassword: string(hash)}

	tests := []struct {
		name        string
		repo        *repositorytest.FakeUserRepository
		sessionErr  error
		body        string
		wantStatus  int
		wantMessage string
	}{
		{"invalid JSON", &repositorytest.FakeUserRepository{User: stored}, nil, `{json unable to decode`,
			http.StatusBadRequest, "invalid body"},
		{"wrong password", &repositorytest.FakeUserRepository{User: stored}, nil, `{"email":"a@example.com","password":"password2"}`,
			http.StatusUnauthorized, "incorrect email or password"},
		{"unknown email", &repositorytest.FakeUserRepository{User: stored}, nil, `{"email":"b@example.com","password":"password1"}`,
			http.StatusUnauthorized, "incorrect email or password"},
		{"missing fields", &repositorytest.FakeUserRepository{User: stored}, nil, `{}`,
			http.StatusUnauthorized, "incorrect email or password"},
		{"user repository error is hidden", &repositorytest.FakeUserRepository{Err: errors.New("db down")}, nil, `{"email":"a@example.com","password":"password1"}`,
			http.StatusInternalServerError, "internal server error"},
		{"session repository error is hidden", &repositorytest.FakeUserRepository{User: stored}, errors.New("db down"), `{"email":"a@example.com","password":"password1"}`,
			http.StatusInternalServerError, "internal server error"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := newTestAuthHandler(tt.repo, &repositorytest.FakeSessionRepository{Err: tt.sessionErr})

			rec := post(h.SignIn, tt.body)

			if rec.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			if got := decodeBody(t, rec)["message"]; got != tt.wantMessage {
				t.Errorf("message = %v, want %q", got, tt.wantMessage)
			}
		})
	}
}
