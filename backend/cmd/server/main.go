package main

import (
	"context"
	"database/sql"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "github.com/lib/pq"

	accountsapp "github.com/flashcards-app/backend/accounts/app"
	accountsinfra "github.com/flashcards-app/backend/accounts/infra"
	accountsports "github.com/flashcards-app/backend/accounts/ports"
	libinfra "github.com/flashcards-app/backend/library/infra"
	"github.com/flashcards-app/backend/platform/auth"
	"github.com/flashcards-app/backend/platform/cleanup"
	"github.com/flashcards-app/backend/platform/router"
	sharingapp "github.com/flashcards-app/backend/sharing/app"
	sharinginfra "github.com/flashcards-app/backend/sharing/infra"
	sharingports "github.com/flashcards-app/backend/sharing/ports"
	syncapp "github.com/flashcards-app/backend/sync/app"
	syncinfra "github.com/flashcards-app/backend/sync/infra"
	syncports "github.com/flashcards-app/backend/sync/ports"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo})))

	dsn := mustEnv("DATABASE_URL")
	jwtSecret := []byte(mustEnv("JWT_SECRET"))
	addr := envOr("ADDR", ":8080")

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		slog.Error("db open", "err", err)
		os.Exit(1)
	}
	defer db.Close()
	if err := db.Ping(); err != nil {
		slog.Error("db ping", "err", err)
		os.Exit(1)
	}

	jwtIssuer := auth.NewJWTIssuer(jwtSecret, 15*time.Minute)

	// ---- repos ----
	learnerRepo := accountsinfra.NewLearnerRepository(db)
	tokenRepo := accountsinfra.NewRefreshTokenRepository(db)
	setRepo := libinfra.NewSetRepository(db)
	cardRepo := libinfra.NewCardRepository(db)
	reviewMarkRepo := libinfra.NewReviewMarkRepository(db)
	sideRepo := libinfra.NewSideRepository(db)
	processedMutRepo := syncinfra.NewProcessedMutationRepository(db)
	conflictCopyRepo := syncinfra.NewConflictCopyRepository(db)
	shareLinkRepo := sharinginfra.NewShareLinkRepository(db)
	forkRepo := sharinginfra.NewForkRepository(db)

	// ---- use-cases ----
	pushUC := &syncapp.PushUseCase{
		Sets: setRepo, Cards: cardRepo, Sides: sideRepo,
		ReviewMarks: reviewMarkRepo, Processed: processedMutRepo,
		ConflictCopies: conflictCopyRepo,
	}
	pullUC := &syncapp.PullUseCase{
		Sets: setRepo, Cards: cardRepo, Sides: sideRepo,
		ReviewMarks: reviewMarkRepo, ConflictCopies: conflictCopyRepo,
	}

	registerUC := &accountsapp.RegisterUseCase{
		Learners: learnerRepo, Tokens: tokenRepo,
		TokenIssuer: jwtIssuer, RefreshTTL: 30 * 24 * time.Hour,
	}
	loginUC := &accountsapp.LoginUseCase{
		Learners:    learnerRepo,
		Tokens:      tokenRepo,
		TokenIssuer: jwtIssuer,
		Register:    registerUC,
	}
	refreshUC := &accountsapp.RefreshUseCase{Tokens: tokenRepo, TokenIssuer: jwtIssuer}
	logoutUC := &accountsapp.LogoutUseCase{Tokens: tokenRepo}

	createLinkUC := &sharingapp.CreateShareLinkUseCase{Links: shareLinkRepo, Sets: setRepo}
	revokeLinkUC := &sharingapp.RevokeShareLinkUseCase{Links: shareLinkRepo}
	previewLinkUC := &sharingapp.PreviewShareLinkUseCase{Links: shareLinkRepo, Sets: setRepo, Cards: cardRepo}
	idempotencyStore := sharinginfra.NewInMemForkIdempotencyStore()
	acceptForkUC := &sharingapp.AcceptForkUseCase{
		Links:       shareLinkRepo,
		Cards:       cardRepo,
		Fork:        forkRepo,
		Idempotency: idempotencyStore,
	}
	listLinksUC := &sharingports.ListShareLinksUseCase{Links: shareLinkRepo, Sets: setRepo}

	// ---- handlers ----
	authHandler := &accountsports.AuthHandler{
		Register: registerUC, Login: loginUC, Refresh: refreshUC, Logout: logoutUC,
	}
	syncHandler := &syncports.SyncHandler{Push: pushUC, Pull: pullUC}
	sharingHandler := &sharingports.SharingHandler{
		CreateLink:  createLinkUC,
		ListLinks:   listLinksUC,
		RevokeLink:  revokeLinkUC,
		PreviewLink: previewLinkUC,
		AcceptFork:  acceptForkUC,
	}

	mux := router.New(router.Config{
		Auth:     authHandler,
		Sync:     syncHandler,
		Sharing:  sharingHandler,
		Verifier: jwtIssuer,
	})

	// ---- cleanup job ----
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()
	cleanupJob := cleanup.NewJob(
		libinfra.NewPgTombstonePurger(db),
		syncinfra.NewPgConflictCopyPurger(db),
		30*24*time.Hour,
	)
	go cleanupJob.Start(ctx, 6*time.Hour)

	srv := &http.Server{Addr: addr, Handler: mux}
	go func() {
		<-ctx.Done()
		shutCtx, done := context.WithTimeout(context.Background(), 10*time.Second)
		defer done()
		_ = srv.Shutdown(shutCtx)
	}()
	slog.Info("server starting", "addr", addr)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		slog.Error("server", "err", err)
		os.Exit(1)
	}
}

func mustEnv(key string) string {
	v := os.Getenv(key)
	if v == "" {
		slog.Error("required env var missing", "key", key)
		os.Exit(1)
	}
	return v
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
