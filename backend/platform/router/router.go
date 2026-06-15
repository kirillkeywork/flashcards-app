package router

import (
	"log/slog"
	"net/http"
	"time"

	accountsports "github.com/flashcards-app/backend/accounts/ports"
	"github.com/flashcards-app/backend/platform/middleware"
	sharingports "github.com/flashcards-app/backend/sharing/ports"
	syncports "github.com/flashcards-app/backend/sync/ports"
)

// Config holds all handler dependencies needed to build the mux.
type Config struct {
	Auth     *accountsports.AuthHandler
	Sync     *syncports.SyncHandler
	Sharing  *sharingports.SharingHandler
	Verifier middleware.TokenVerifier
}

// New wires all routes onto a new ServeMux.
//
// Auth endpoints are public; all others require Bearer token.
func New(cfg Config) *http.ServeMux {
	mux := http.NewServeMux()
	bearer := middleware.BearerAuth(cfg.Verifier)

	// ---- public auth routes ----
	mux.HandleFunc("POST /api/v1/auth/register", logged(cfg.Auth.HandleRegister))
	mux.HandleFunc("POST /api/v1/auth/login", logged(cfg.Auth.HandleLogin))
	mux.HandleFunc("POST /api/v1/auth/refresh", logged(cfg.Auth.HandleRefresh))
	mux.HandleFunc("POST /api/v1/auth/logout", logged(cfg.Auth.HandleLogout))

	// ---- public share-link preview (AC-12: no auth required) ----
	mux.HandleFunc("GET /api/v1/share-links/{token}", logged(cfg.Sharing.HandlePreviewShareLink))

	// ---- authenticated sync routes ----
	mux.HandleFunc("POST /api/v1/sync/push", logged(bearer(http.HandlerFunc(cfg.Sync.HandlePush)).ServeHTTP))
	mux.HandleFunc("GET /api/v1/sync/pull", logged(bearer(http.HandlerFunc(cfg.Sync.HandlePull)).ServeHTTP))

	// ---- authenticated sharing routes ----
	mux.HandleFunc("POST /api/v1/sets/{set_id}/share-links", logged(bearer(http.HandlerFunc(cfg.Sharing.HandleCreateShareLink)).ServeHTTP))
	mux.HandleFunc("GET /api/v1/sets/{set_id}/share-links", logged(bearer(http.HandlerFunc(cfg.Sharing.HandleListShareLinks)).ServeHTTP))
	mux.HandleFunc("DELETE /api/v1/sets/{set_id}/share-links/{link_id}", logged(bearer(http.HandlerFunc(cfg.Sharing.HandleRevokeShareLink)).ServeHTTP))
	mux.HandleFunc("POST /api/v1/share-links/{token}/accept", logged(bearer(http.HandlerFunc(cfg.Sharing.HandleAcceptFork)).ServeHTTP))

	return mux
}

func logged(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rw := &statusRecorder{ResponseWriter: w, code: http.StatusOK}
		h(rw, r)
		slog.Info("http",
			"method", r.Method,
			"path", r.URL.Path,
			"status", rw.code,
			"duration_ms", time.Since(start).Milliseconds(),
		)
	}
}

type statusRecorder struct {
	http.ResponseWriter
	code int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.code = code
	r.ResponseWriter.WriteHeader(code)
}
