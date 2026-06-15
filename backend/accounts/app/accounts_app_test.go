package app_test

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/flashcards-app/backend/accounts/app"
	"github.com/flashcards-app/backend/accounts/domain"
	"github.com/google/uuid"
)

// --- fakes ---

type fakeLearnerStore struct {
	mu      sync.Mutex
	byEmail map[string]domain.Learner
	byID    map[uuid.UUID]domain.Learner
}

func newFakeLearnerStore() *fakeLearnerStore {
	return &fakeLearnerStore{
		byEmail: make(map[string]domain.Learner),
		byID:    make(map[uuid.UUID]domain.Learner),
	}
}

func (f *fakeLearnerStore) Create(_ context.Context, l domain.Learner) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if _, exists := f.byEmail[l.Email]; exists {
		return errFakeDuplicate
	}
	id := uuid.New()
	l.ID = id
	f.byEmail[l.Email] = l
	f.byID[id] = l
	return nil
}

var errFakeDuplicate = &fakeDupErr{}

type fakeDupErr struct{}

func (e *fakeDupErr) Error() string { return "duplicate" }
func (e *fakeDupErr) Code() string  { return "23505" }

func (f *fakeLearnerStore) FindByEmail(_ context.Context, email string) (domain.Learner, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	l, ok := f.byEmail[email]
	if !ok {
		return domain.Learner{}, domain.ErrEmailBlank // reuse any sentinel
	}
	return l, nil
}

func (f *fakeLearnerStore) FindByID(_ context.Context, id uuid.UUID) (domain.Learner, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	l, ok := f.byID[id]
	if !ok {
		return domain.Learner{}, domain.ErrEmailBlank
	}
	return l, nil
}

type fakeTokenStore struct {
	mu     sync.Mutex
	byHash map[string]domain.RefreshToken
}

func newFakeTokenStore() *fakeTokenStore {
	return &fakeTokenStore{byHash: make(map[string]domain.RefreshToken)}
}

func (f *fakeTokenStore) Create(_ context.Context, t domain.RefreshToken) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.byHash[t.TokenHash] = t
	return nil
}

func (f *fakeTokenStore) FindByHash(_ context.Context, hash string) (domain.RefreshToken, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	t, ok := f.byHash[hash]
	if !ok {
		return domain.RefreshToken{}, domain.ErrRefreshTokenExpired
	}
	return t, nil
}

func (f *fakeTokenStore) RevokeByHash(_ context.Context, hash string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	t, ok := f.byHash[hash]
	if !ok {
		return nil
	}
	now := time.Now().UTC()
	t.RevokedAt = &now
	f.byHash[hash] = t
	return nil
}

func (f *fakeTokenStore) RevokeAllForLearner(_ context.Context, learnerID uuid.UUID) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	now := time.Now().UTC()
	for h, t := range f.byHash {
		if t.LearnerID == learnerID {
			t.RevokedAt = &now
			f.byHash[h] = t
		}
	}
	return nil
}

type fakeIssuer struct{}

func (fakeIssuer) Issue(id uuid.UUID) (string, error) { return "access-token-for-" + id.String(), nil }

func buildUseCases() (*app.RegisterUseCase, *app.LoginUseCase, *app.RefreshUseCase, *app.LogoutUseCase) {
	ls := newFakeLearnerStore()
	ts := newFakeTokenStore()
	iss := fakeIssuer{}
	reg := &app.RegisterUseCase{Learners: ls, Tokens: ts, TokenIssuer: iss, RefreshTTL: 7 * 24 * time.Hour}
	login := &app.LoginUseCase{Learners: ls, Tokens: ts, TokenIssuer: iss, Register: reg}
	refresh := &app.RefreshUseCase{Tokens: ts, TokenIssuer: iss}
	logout := &app.LogoutUseCase{Tokens: ts}
	return reg, login, refresh, logout
}

// --- tests ---

func TestRegisterLoginRefreshLogout_RoundTrip(t *testing.T) {
	reg, login, refresh, logout := buildUseCases()
	ctx := context.Background()

	tokens, err := reg.Execute(ctx, "alice@example.test", "password123")
	if err != nil {
		t.Fatalf("Register: %v", err)
	}
	if tokens.AccessToken == "" || tokens.RefreshToken == "" {
		t.Fatal("Register must return non-empty tokens")
	}

	loginTokens, err := login.Execute(ctx, "alice@example.test", "password123")
	if err != nil {
		t.Fatalf("Login: %v", err)
	}
	if loginTokens.AccessToken == "" {
		t.Fatal("Login must return access token")
	}

	refreshed, err := refresh.Execute(ctx, loginTokens.RefreshToken)
	if err != nil {
		t.Fatalf("Refresh: %v", err)
	}
	if refreshed.AccessToken == "" {
		t.Fatal("Refresh must return new access token")
	}

	if err := logout.Execute(ctx, loginTokens.RefreshToken); err != nil {
		t.Fatalf("Logout: %v", err)
	}

	// Token should be invalid after logout.
	_, err = refresh.Execute(ctx, loginTokens.RefreshToken)
	if err != app.ErrTokenInvalid {
		t.Fatalf("After logout, refresh should return ErrTokenInvalid, got %v", err)
	}
}

func TestLogin_WrongPasswordReturnsErrInvalidCredentials(t *testing.T) {
	reg, login, _, _ := buildUseCases()
	ctx := context.Background()
	_, _ = reg.Execute(ctx, "bob@example.test", "correct")
	_, err := login.Execute(ctx, "bob@example.test", "wrong")
	if err != app.ErrInvalidCredentials {
		t.Fatalf("expected ErrInvalidCredentials, got %v", err)
	}
}

func TestLogin_WrongEmailReturnsErrInvalidCredentials(t *testing.T) {
	_, login, _, _ := buildUseCases()
	ctx := context.Background()
	_, err := login.Execute(ctx, "nobody@example.test", "pw")
	if err != app.ErrInvalidCredentials {
		t.Fatalf("expected ErrInvalidCredentials (no existence signal), got %v", err)
	}
}

func TestRegister_DuplicateEmailReturnsErrEmailAlreadyRegistered(t *testing.T) {
	reg, _, _, _ := buildUseCases()
	ctx := context.Background()
	_, _ = reg.Execute(ctx, "carol@example.test", "pw1")
	_, err := reg.Execute(ctx, "carol@example.test", "pw2")
	if err != app.ErrEmailAlreadyRegistered {
		t.Fatalf("expected ErrEmailAlreadyRegistered, got %v", err)
	}
}
