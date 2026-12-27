package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func testAuthHandler() *AuthHandler {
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
