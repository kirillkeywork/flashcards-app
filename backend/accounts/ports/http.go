package ports

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	accountsapp "github.com/flashcards-app/backend/accounts/app"
	platformports "github.com/flashcards-app/backend/platform/ports"
)

// ---- use-case interfaces ----

type registrar interface {
	Execute(ctx context.Context, email, password string) (accountsapp.AuthTokens, error)
}

type loginner interface {
	Execute(ctx context.Context, email, password string) (accountsapp.AuthTokens, error)
}

type refresher interface {
	Execute(ctx context.Context, plainRefreshToken string) (accountsapp.AuthTokens, error)
}

type logouter interface {
	Execute(ctx context.Context, plainRefreshToken string) error
}

// AuthHandler groups all /auth/* HTTP handlers.
type AuthHandler struct {
	Register registrar
	Login    loginner
	Refresh  refresher
	Logout   logouter
}

// ---- wire types ----

type registerReq struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type loginReq struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type refreshReq struct {
	RefreshToken string `json:"refresh_token"`
}

type logoutReq struct {
	RefreshToken string `json:"refresh_token"`
}

type authTokensResp struct {
	AccessToken           string    `json:"access_token"`
	RefreshToken          string    `json:"refresh_token"`
	AccessTokenExpiresAt  time.Time `json:"access_token_expires_at"`
}

func tokensToResp(t accountsapp.AuthTokens) authTokensResp {
	return authTokensResp{
		AccessToken:          t.AccessToken,
		RefreshToken:         t.RefreshToken,
		AccessTokenExpiresAt: time.Now().UTC().Add(15 * time.Minute), // TTL set by T14 JWT issuer
	}
}

// ---- handlers ----

func (h *AuthHandler) HandleRegister(w http.ResponseWriter, r *http.Request) {
	var req registerReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		platformports.WriteError(w, http.StatusUnprocessableEntity, "auth.invalid_input", "Request body is malformed.")
		return
	}
	tokens, err := h.Register.Execute(r.Context(), req.Email, req.Password)
	if err != nil {
		switch {
		case errors.Is(err, accountsapp.ErrEmailAlreadyRegistered):
			platformports.WriteError(w, http.StatusConflict, "auth.email_already_registered", "An account with this email already exists.")
		case errors.Is(err, accountsapp.ErrInvalidCredentials):
			platformports.WriteError(w, http.StatusUnprocessableEntity, "auth.invalid_input", "Email must be a valid address.")
		default:
			platformports.WriteError(w, http.StatusUnprocessableEntity, "auth.invalid_input", err.Error())
		}
		return
	}
	platformports.WriteJSON(w, http.StatusCreated, tokensToResp(tokens))
}

func (h *AuthHandler) HandleLogin(w http.ResponseWriter, r *http.Request) {
	var req loginReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		platformports.WriteError(w, http.StatusUnprocessableEntity, "auth.invalid_input", "Request body is malformed.")
		return
	}
	tokens, err := h.Login.Execute(r.Context(), req.Email, req.Password)
	if err != nil {
		if errors.Is(err, accountsapp.ErrInvalidCredentials) {
			platformports.WriteError(w, http.StatusUnauthorized, "auth.invalid_credentials", "Email or password is incorrect.")
			return
		}
		platformports.WriteError(w, http.StatusInternalServerError, "internal", "Unexpected error.")
		return
	}
	platformports.WriteJSON(w, http.StatusOK, tokensToResp(tokens))
}

func (h *AuthHandler) HandleRefresh(w http.ResponseWriter, r *http.Request) {
	var req refreshReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		platformports.WriteError(w, http.StatusUnprocessableEntity, "auth.invalid_input", "Request body is malformed.")
		return
	}
	tokens, err := h.Refresh.Execute(r.Context(), req.RefreshToken)
	if err != nil {
		if errors.Is(err, accountsapp.ErrTokenInvalid) {
			platformports.WriteError(w, http.StatusUnauthorized, "auth.refresh_token_invalid", "Refresh token is expired or has been revoked.")
			return
		}
		platformports.WriteError(w, http.StatusInternalServerError, "internal", "Unexpected error.")
		return
	}
	platformports.WriteJSON(w, http.StatusOK, tokensToResp(tokens))
}

func (h *AuthHandler) HandleLogout(w http.ResponseWriter, r *http.Request) {
	var req logoutReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		platformports.WriteError(w, http.StatusUnprocessableEntity, "auth.invalid_input", "Request body is malformed.")
		return
	}
	if err := h.Logout.Execute(r.Context(), req.RefreshToken); err != nil {
		platformports.WriteError(w, http.StatusInternalServerError, "internal", "Unexpected error.")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
