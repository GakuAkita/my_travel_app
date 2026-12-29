package handler

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"my_travel_backend/internal/model"
	"my_travel_backend/internal/repository"
	"my_travel_backend/internal/service"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

// fakeUserRepository finds only user. If err is set, every method returns it.
type fakeUserRepository struct {
	user *model.User
	err  error
}

func (r *fakeUserRepository) Create(ctx context.Context, email string, hashedPassword string) (*model.User, error) {
	if r.err != nil {
		return nil, r.err
	}
	return &model.User{ID: "user-id", Email: email, HashedPassword: hashedPassword}, nil
}

func (r *fakeUserRepository) FindByEmail(ctx context.Context, email string) (*model.User, error) {
	if r.err != nil {
		return nil, r.err
	}
	if r.user == nil || r.user.Email != email {
		return nil, repository.ErrUserNotFound
	}
	return r.user, nil
}

func newTestAuthHandler(repo repository.IUserRepository) *AuthHandler {
	return NewAuthHandler(slog.New(slog.DiscardHandler), service.NewAuthService(repo))
}

// post calls h with a JSON body and returns the recorded response.
func post(h gin.HandlerFunc, body string) *httptest.ResponseRecorder {
	gin.SetMode(gin.TestMode)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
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
	h := newTestAuthHandler(&fakeUserRepository{})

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
	h := newTestAuthHandler(&fakeUserRepository{
		user: &model.User{ID: "user-id", Email: "a@example.com", HashedPassword: string(hash)},
	})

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
}

func TestSignIn_Error(t *testing.T) {
	hash, err := bcrypt.GenerateFromPassword([]byte("password1"), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	stored := &model.User{ID: "user-id", Email: "a@example.com", HashedPassword: string(hash)}

	tests := []struct {
		name        string
		repo        *fakeUserRepository
		body        string
		wantStatus  int
		wantMessage string
	}{
		{"invalid JSON", &fakeUserRepository{user: stored}, `{json unable to decode`,
			http.StatusBadRequest, "invalid body"},
		{"wrong password", &fakeUserRepository{user: stored}, `{"email":"a@example.com","password":"password2"}`,
			http.StatusUnauthorized, "incorrect email or password"},
		{"unknown email", &fakeUserRepository{user: stored}, `{"email":"b@example.com","password":"password1"}`,
			http.StatusUnauthorized, "incorrect email or password"},
		{"missing fields", &fakeUserRepository{user: stored}, `{}`,
			http.StatusUnauthorized, "incorrect email or password"},
		{"repository error is hidden", &fakeUserRepository{err: errors.New("db down")}, `{"email":"a@example.com","password":"password1"}`,
			http.StatusInternalServerError, "internal server error"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := post(newTestAuthHandler(tt.repo).SignIn, tt.body)

			if rec.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			if got := decodeBody(t, rec)["message"]; got != tt.wantMessage {
				t.Errorf("message = %v, want %q", got, tt.wantMessage)
			}
		})
	}
}
