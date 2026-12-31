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
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
	req.Header.Set("X-Client", client)
	return serve(h, req)
}

// serve calls h with req and returns the recorded response.
func serve(h gin.HandlerFunc, req *http.Request) *httptest.ResponseRecorder {
	gin.SetMode(gin.TestMode)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = req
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

// signedIn returns a handler with one signed-in user, the user's session token,
// and the session repository behind the handler.
func signedIn(t *testing.T) (*AuthHandler, string, *repositorytest.FakeSessionRepository) {
	t.Helper()
	hash, err := bcrypt.GenerateFromPassword([]byte("password1"), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	sessions := &repositorytest.FakeSessionRepository{}
	h := newTestAuthHandler(&repositorytest.FakeUserRepository{
		User: &model.User{ID: "user-id", Email: "a@example.com", HashedPassword: string(hash)},
	}, sessions)

	rec := post(h.SignIn, `{"email":"a@example.com","password":"password1"}`)
	token, _ := decodeBody(t, rec)["token"].(string)
	if token == "" {
		t.Fatalf("sign-in returned no token, status: %d, body: %s", rec.Code, rec.Body)
	}
	return h, token, sessions
}

func bearerRequest(token string) *http.Request {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	return req
}

func webRequest(token string) *http.Request {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("X-Client", "web")
	req.AddCookie(&http.Cookie{Name: sessionCookie, Value: token})
	return req
}

// checkMeBody checks that rec has the signed-in user and no secrets.
func checkMeBody(t *testing.T, rec *httptest.ResponseRecorder) {
	t.Helper()
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d, body: %s", rec.Code, http.StatusOK, rec.Body)
	}
	body := decodeBody(t, rec)
	if body["user_id"] != "user-id" || body["email"] != "a@example.com" {
		t.Errorf("unexpected body: %v", body)
	}
	if strings.Contains(rec.Body.String(), "$2a$") {
		t.Error("response contains the password hash")
	}
}

func TestMe_Mobile(t *testing.T) {
	h, token, _ := signedIn(t)

	rec := serve(h.Me, bearerRequest(token))

	checkMeBody(t, rec)
	if cookies := rec.Result().Cookies(); len(cookies) != 0 {
		t.Errorf("cookies = %v, want none for a non-web client", cookies)
	}
}

// The session is extended in the database, so the browser's cookie must be too.
func TestMe_WebExtendsCookie(t *testing.T) {
	h, token, _ := signedIn(t)

	rec := serve(h.Me, webRequest(token))

	checkMeBody(t, rec)
	cookies := rec.Result().Cookies()
	if len(cookies) != 1 {
		t.Fatalf("got %d cookies, want 1", len(cookies))
	}
	c := cookies[0]
	if c.Name != sessionCookie || c.Value != token {
		t.Errorf("cookie = %v, want %q with the same token", c, sessionCookie)
	}
	if want := int(service.SessionDuration.Seconds()); c.MaxAge != want {
		t.Errorf("MaxAge = %d, want %d", c.MaxAge, want)
	}
}

func TestMe_Error(t *testing.T) {
	h, token, _ := signedIn(t)
	noPrefix := httptest.NewRequest(http.MethodGet, "/", nil)
	noPrefix.Header.Set("Authorization", token)
	webNoCookie := httptest.NewRequest(http.MethodGet, "/", nil)
	webNoCookie.Header.Set("X-Client", "web")

	tests := []struct {
		name string
		req  *http.Request
	}{
		{"no Authorization header", httptest.NewRequest(http.MethodGet, "/", nil)},
		{"no Bearer prefix", noPrefix},
		{"unknown token", bearerRequest("unknown")},
		{"web without a cookie", webNoCookie},
		{"web with an unknown token", webRequest("unknown")},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := serve(h.Me, tt.req)

			if rec.Code != http.StatusUnauthorized {
				t.Errorf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
			}
			if got := decodeBody(t, rec)["message"]; got != "authentication required" {
				t.Errorf("message = %v, want %q", got, "authentication required")
			}
			if cookies := rec.Result().Cookies(); len(cookies) != 0 {
				t.Errorf("cookies = %v, want none", cookies)
			}
		})
	}
}

// A database failure must not be a 401, or the client would sign the user out.
func TestMe_RepositoryErrorIsHidden(t *testing.T) {
	h, token, sessions := signedIn(t)
	sessions.Err = errors.New("db down")

	rec := serve(h.Me, bearerRequest(token))

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
	}
	if got := decodeBody(t, rec)["message"]; got != "internal server error" {
		t.Errorf("message = %v, want %q", got, "internal server error")
	}
}

func TestSignOut_Mobile(t *testing.T) {
	h, token, sessions := signedIn(t)

	rec := serve(h.SignOut, bearerRequest(token))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d, body: %s", rec.Code, http.StatusOK, rec.Body)
	}
	if len(sessions.Created) != 0 {
		t.Errorf("sessions = %+v, want none after sign-out", sessions.Created)
	}
	if cookies := rec.Result().Cookies(); len(cookies) != 0 {
		t.Errorf("cookies = %v, want none for a non-web client", cookies)
	}
	if rec := serve(h.Me, bearerRequest(token)); rec.Code != http.StatusUnauthorized {
		t.Errorf("Me after sign-out: status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
}

func TestSignOut_WebClearsCookie(t *testing.T) {
	h, token, sessions := signedIn(t)

	rec := serve(h.SignOut, webRequest(token))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d, body: %s", rec.Code, http.StatusOK, rec.Body)
	}
	if len(sessions.Created) != 0 {
		t.Errorf("sessions = %+v, want none after sign-out", sessions.Created)
	}
	cookies := rec.Result().Cookies()
	if len(cookies) != 1 {
		t.Fatalf("got %d cookies, want 1", len(cookies))
	}
	c := cookies[0]
	// The browser only replaces its cookie if the name and path are the same.
	if c.Name != sessionCookie || c.Path != "/" {
		t.Errorf("cookie = %v, want %q with path /", c, sessionCookie)
	}
	if c.Value != "" || c.MaxAge >= 0 {
		t.Errorf("cookie = %v, want an empty value that expires now", c)
	}
}

// Without a token the session can't be ended, so the client must not be told
// that it was.
func TestSignOut_NoToken(t *testing.T) {
	webNoCookie := httptest.NewRequest(http.MethodPost, "/", nil)
	webNoCookie.Header.Set("X-Client", "web")

	tests := []struct {
		name string
		req  *http.Request
	}{
		{"no Authorization header", httptest.NewRequest(http.MethodPost, "/", nil)},
		{"web without a cookie", webNoCookie},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h, _, sessions := signedIn(t)

			rec := serve(h.SignOut, tt.req)

			if rec.Code != http.StatusUnauthorized {
				t.Errorf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
			}
			if len(sessions.Created) != 1 {
				t.Errorf("got %d sessions, want 1", len(sessions.Created))
			}
		})
	}
}

// The session is still alive, so the browser must keep the cookie to try again.
func TestSignOut_RepositoryErrorKeepsCookie(t *testing.T) {
	h, token, sessions := signedIn(t)
	sessions.Err = errors.New("db down")

	rec := serve(h.SignOut, webRequest(token))

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
	}
	if got := decodeBody(t, rec)["message"]; got != "internal server error" {
		t.Errorf("message = %v, want %q", got, "internal server error")
	}
	if cookies := rec.Result().Cookies(); len(cookies) != 0 {
		t.Errorf("cookies = %v, want none", cookies)
	}
}
