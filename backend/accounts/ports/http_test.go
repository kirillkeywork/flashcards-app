package ports_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	accountsapp "github.com/flashcards-app/backend/accounts/app"
	accountsports "github.com/flashcards-app/backend/accounts/ports"
	platformports "github.com/flashcards-app/backend/platform/ports"
)

// ---- fakes ----

type fakeRegistrar struct{ err error }

func (f *fakeRegistrar) Execute(_ context.Context, _, _ string) (accountsapp.AuthTokens, error) {
	if f.err != nil { return accountsapp.AuthTokens{}, f.err }
	return accountsapp.AuthTokens{AccessToken: "access", RefreshToken: "refresh"}, nil
}

type fakeLoginner struct{ err error }

func (f *fakeLoginner) Execute(_ context.Context, _, _ string) (accountsapp.AuthTokens, error) {
	if f.err != nil { return accountsapp.AuthTokens{}, f.err }
	return accountsapp.AuthTokens{AccessToken: "access", RefreshToken: "refresh"}, nil
}

type fakeRefresher struct{ err error }

func (f *fakeRefresher) Execute(_ context.Context, _ string) (accountsapp.AuthTokens, error) {
	if f.err != nil { return accountsapp.AuthTokens{}, f.err }
	return accountsapp.AuthTokens{AccessToken: "new-access", RefreshToken: "refresh"}, nil
}

type fakeLogout struct{ err error }

func (f *fakeLogout) Execute(_ context.Context, _ string) error { return f.err }

func newAuthHandler(regErr, loginErr, refreshErr, logoutErr error) *accountsports.AuthHandler {
	return &accountsports.AuthHandler{
		Register: &fakeRegistrar{err: regErr},
		Login:    &fakeLoginner{err: loginErr},
		Refresh:  &fakeRefresher{err: refreshErr},
		Logout:   &fakeLogout{err: logoutErr},
	}
}

// ---- test helpers ----

func doRequest(t *testing.T, handler http.HandlerFunc, body any) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		json.NewEncoder(&buf).Encode(body)
	}
	req := httptest.NewRequest("POST", "/", &buf)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	handler(w, req)
	return w
}

func assertStatus(t *testing.T, w *httptest.ResponseRecorder, want int) {
	t.Helper()
	if w.Code != want {
		t.Fatalf("expected status %d, got %d (body: %s)", want, w.Code, w.Body.String())
	}
}

func assertErrorCode(t *testing.T, w *httptest.ResponseRecorder, want string) {
	t.Helper()
	var body platformports.ErrorBody
	json.NewDecoder(w.Body).Decode(&body)
	if body.Code != want {
		t.Fatalf("expected error code %q, got %q (body: %s)", want, body.Code, w.Body.String())
	}
}

// ---- tests ----

func TestAuthHandler_Register_201(t *testing.T) {
	h := newAuthHandler(nil, nil, nil, nil)
	w := doRequest(t, h.HandleRegister, map[string]string{"email": "alice@example.test", "password": "pass"})
	assertStatus(t, w, http.StatusCreated)
}

func TestAuthHandler_Register_409_DuplicateEmail(t *testing.T) {
	h := newAuthHandler(accountsapp.ErrEmailAlreadyRegistered, nil, nil, nil)
	w := doRequest(t, h.HandleRegister, map[string]string{"email": "alice@example.test", "password": "pass"})
	assertStatus(t, w, http.StatusConflict)
	assertErrorCode(t, w, "auth.email_already_registered")
}

func TestAuthHandler_Login_200(t *testing.T) {
	h := newAuthHandler(nil, nil, nil, nil)
	w := doRequest(t, h.HandleLogin, map[string]string{"email": "alice@example.test", "password": "pass"})
	assertStatus(t, w, http.StatusOK)
}

func TestAuthHandler_Login_401_InvalidCredentials(t *testing.T) {
	h := newAuthHandler(nil, accountsapp.ErrInvalidCredentials, nil, nil)
	w := doRequest(t, h.HandleLogin, map[string]string{"email": "alice@example.test", "password": "wrong"})
	assertStatus(t, w, http.StatusUnauthorized)
	assertErrorCode(t, w, "auth.invalid_credentials")
}

func TestAuthHandler_Refresh_200(t *testing.T) {
	h := newAuthHandler(nil, nil, nil, nil)
	w := doRequest(t, h.HandleRefresh, map[string]string{"refresh_token": "tok"})
	assertStatus(t, w, http.StatusOK)
}

func TestAuthHandler_Refresh_401_InvalidToken(t *testing.T) {
	h := newAuthHandler(nil, nil, accountsapp.ErrTokenInvalid, nil)
	w := doRequest(t, h.HandleRefresh, map[string]string{"refresh_token": "expired"})
	assertStatus(t, w, http.StatusUnauthorized)
	assertErrorCode(t, w, "auth.refresh_token_invalid")
}

func TestAuthHandler_Logout_204(t *testing.T) {
	h := newAuthHandler(nil, nil, nil, nil)
	w := doRequest(t, h.HandleLogout, map[string]string{"refresh_token": "tok"})
	assertStatus(t, w, http.StatusNoContent)
}
