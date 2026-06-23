package ports

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	libdomain "github.com/flashcards-app/backend/library/domain"
	platformports "github.com/flashcards-app/backend/platform/ports"
	sharingapp "github.com/flashcards-app/backend/sharing/app"
	shareddomain "github.com/flashcards-app/backend/sharing/domain"
	"github.com/google/uuid"
)

// ---- use-case interfaces ----

type linkCreator interface {
	Execute(ctx context.Context, ownerLearnerID, setID uuid.UUID) (sharingapp.ShareLinkCreated, error)
}

type linkLister interface {
	Execute(ctx context.Context, ownerLearnerID, setID uuid.UUID) ([]shareddomain.ShareLink, error)
}

type linkRevoker interface {
	Execute(ctx context.Context, ownerLearnerID, linkID uuid.UUID) error
}

type linkPreviewer interface {
	Execute(ctx context.Context, plainToken string) (sharingapp.ShareLinkPreview, error)
}

type forkAccepter interface {
	Execute(ctx context.Context, plainToken string, recipientLearnerID, recipientSetID, idempotencyKey uuid.UUID) (sharingapp.ForkResult, error)
}

// SharingHandler groups all /sets/{id}/share-links and /share-links/* handlers.
type SharingHandler struct {
	CreateLink  linkCreator
	ListLinks   linkLister
	RevokeLink  linkRevoker
	PreviewLink linkPreviewer
	AcceptFork  forkAccepter
}

// ---- wire types ----

type createShareLinkResp struct {
	LinkID     uuid.UUID `json:"link_id"`
	PlainToken string    `json:"token"`
}

type shareLinkJSON struct {
	ID        uuid.UUID  `json:"id"`
	SetID     uuid.UUID  `json:"set_id"`
	Status    string     `json:"status"`
	RevokedAt *time.Time `json:"revoked_at"`
	CreatedAt time.Time  `json:"created_at"`
}

type previewResp struct {
	SetName   string `json:"set_name"`
	CardCount int    `json:"card_count"`
}

type acceptReq struct {
	RecipientSetID uuid.UUID `json:"recipient_set_id"`
}

type acceptResp struct {
	Set   setJSON   `json:"set"`
	Cards []cardJSON `json:"cards"`
	Sides []sideJSON `json:"sides"`
}

type setJSON struct {
	ID        uuid.UUID  `json:"id"`
	LearnerID uuid.UUID  `json:"learner_id"`
	Name      string     `json:"name"`
	Version   int64      `json:"version"`
	DeletedAt *time.Time `json:"deleted_at"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

type cardJSON struct {
	ID        uuid.UUID  `json:"id"`
	SetID     uuid.UUID  `json:"set_id"`
	LearnerID uuid.UUID  `json:"learner_id"`
	Position  int        `json:"position"`
	Version   int64      `json:"version"`
	DeletedAt *time.Time `json:"deleted_at"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

type sideJSON struct {
	ID        uuid.UUID `json:"id"`
	CardID    uuid.UUID `json:"card_id"`
	Position  int       `json:"position"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ---- handlers ----

// HandleCreateShareLink POST /api/v1/sets/{set_id}/share-links
func (h *SharingHandler) HandleCreateShareLink(w http.ResponseWriter, r *http.Request) {
	ownerID, ok := platformports.LearnerIDFromContext(r.Context())
	if !ok {
		platformports.ErrUnauthenticated(w)
		return
	}
	setID, ok := platformports.ParseUUID(w, r.PathValue("set_id"))
	if !ok {
		return
	}
	created, err := h.CreateLink.Execute(r.Context(), ownerID, setID)
	if err != nil {
		if errors.Is(err, sharingapp.ErrSetNotOwned) {
			platformports.WriteError(w, http.StatusNotFound, "share.set_not_found", "Set not found.")
			return
		}
		platformports.WriteError(w, http.StatusInternalServerError, "internal", "Unexpected error.")
		return
	}
	platformports.WriteJSON(w, http.StatusCreated, createShareLinkResp{
		LinkID: created.LinkID, PlainToken: created.PlainToken,
	})
}

// HandleListShareLinks GET /api/v1/sets/{set_id}/share-links
func (h *SharingHandler) HandleListShareLinks(w http.ResponseWriter, r *http.Request) {
	ownerID, ok := platformports.LearnerIDFromContext(r.Context())
	if !ok {
		platformports.ErrUnauthenticated(w)
		return
	}
	setID, ok := platformports.ParseUUID(w, r.PathValue("set_id"))
	if !ok {
		return
	}
	links, err := h.ListLinks.Execute(r.Context(), ownerID, setID)
	if err != nil {
		platformports.WriteError(w, http.StatusInternalServerError, "internal", "Unexpected error.")
		return
	}
	resp := make([]shareLinkJSON, len(links))
	for i, l := range links {
		resp[i] = shareLinkJSON{
			ID: l.ID, SetID: l.SetID, Status: l.Status,
			RevokedAt: l.RevokedAt, CreatedAt: l.CreatedAt,
		}
	}
	platformports.WriteJSON(w, http.StatusOK, resp)
}

// HandleRevokeShareLink DELETE /api/v1/sets/{set_id}/share-links/{link_id}
func (h *SharingHandler) HandleRevokeShareLink(w http.ResponseWriter, r *http.Request) {
	ownerID, ok := platformports.LearnerIDFromContext(r.Context())
	if !ok {
		platformports.ErrUnauthenticated(w)
		return
	}
	linkID, ok := platformports.ParseUUID(w, r.PathValue("link_id"))
	if !ok {
		return
	}
	if err := h.RevokeLink.Execute(r.Context(), ownerID, linkID); err != nil {
		switch {
		case errors.Is(err, sharingapp.ErrAlreadyRevoked):
			platformports.WriteError(w, http.StatusConflict, "share.already_revoked", "Share link is already revoked.")
		case errors.Is(err, sharingapp.ErrLinkUnavailable):
			platformports.WriteError(w, http.StatusNotFound, "share.not_found", "Share link not found.")
		default:
			platformports.WriteError(w, http.StatusInternalServerError, "internal", "Unexpected error.")
		}
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// HandlePreviewShareLink GET /api/v1/share-links/{token} — no auth required (AC-12)
func (h *SharingHandler) HandlePreviewShareLink(w http.ResponseWriter, r *http.Request) {
	token := r.PathValue("token")
	pv, err := h.PreviewLink.Execute(r.Context(), token)
	if err != nil {
		if errors.Is(err, sharingapp.ErrLinkUnavailable) {
			platformports.WriteError(w, http.StatusNotFound, "share.token_not_found", "Share link is not found or is no longer active.")
			return
		}
		platformports.WriteError(w, http.StatusInternalServerError, "internal", "Unexpected error.")
		return
	}
	platformports.WriteJSON(w, http.StatusOK, previewResp{SetName: pv.SetName, CardCount: pv.CardCount})
}

// HandleAcceptFork POST /api/v1/share-links/{token}/accept
func (h *SharingHandler) HandleAcceptFork(w http.ResponseWriter, r *http.Request) {
	recipientID, ok := platformports.LearnerIDFromContext(r.Context())
	if !ok {
		platformports.ErrUnauthenticated(w)
		return
	}

	idempotencyKeyStr := r.Header.Get("Idempotency-Key")
	idempotencyKey, err := uuid.Parse(idempotencyKeyStr)
	if err != nil {
		platformports.WriteError(w, http.StatusBadRequest, "invalid_param", "Idempotency-Key header must be a valid UUID.")
		return
	}

	var req acceptReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		platformports.WriteError(w, http.StatusUnprocessableEntity, "share.invalid_input", "Request body is malformed.")
		return
	}

	token := r.PathValue("token")
	result, err := h.AcceptFork.Execute(r.Context(), token, recipientID, req.RecipientSetID, idempotencyKey)
	if err != nil {
		if errors.Is(err, sharingapp.ErrLinkUnavailable) {
			platformports.WriteError(w, http.StatusNotFound, "share.token_not_found", "Share link is not found or is no longer active.")
			return
		}
		platformports.WriteError(w, http.StatusInternalServerError, "internal", "Unexpected error.")
		return
	}

	resp := buildAcceptResp(result)
	platformports.WriteJSON(w, http.StatusCreated, resp)
}

func buildAcceptResp(r sharingapp.ForkResult) acceptResp {
	s := r.Set
	resp := acceptResp{
		Set: setJSON{
			ID: s.ID, LearnerID: s.LearnerID, Name: s.Name,
			Version: s.Version, DeletedAt: s.DeletedAt,
			CreatedAt: s.CreatedAt, UpdatedAt: s.UpdatedAt,
		},
		Cards: make([]cardJSON, len(r.Cards)),
		Sides: make([]sideJSON, len(r.Sides)),
	}
	for i, c := range r.Cards {
		resp.Cards[i] = cardJSON{
			ID: c.ID, SetID: c.SetID, LearnerID: c.LearnerID,
			Position: c.Position, Version: c.Version, DeletedAt: c.DeletedAt,
			CreatedAt: c.CreatedAt, UpdatedAt: c.UpdatedAt,
		}
	}
	for i, side := range r.Sides {
		resp.Sides[i] = sideJSON{
			ID: side.ID, CardID: side.CardID, Position: side.Position,
			Content: side.Content, CreatedAt: side.CreatedAt, UpdatedAt: side.UpdatedAt,
		}
	}
	return resp
}

// ListShareLinksUseCase is a thin adapter if the sharing/app doesn't have a listLinks use-case yet.
// Define it inline here for T13; T14 wires the real SetRepository.
type ListShareLinksUseCase struct {
	Links interface {
		FindBySet(ctx context.Context, setID, ownerLearnerID uuid.UUID) ([]shareddomain.ShareLink, error)
	}
	Sets interface {
		FindByID(ctx context.Context, id, learnerID uuid.UUID) (libdomain.Set, error)
	}
}

func (uc *ListShareLinksUseCase) Execute(ctx context.Context, ownerLearnerID, setID uuid.UUID) ([]shareddomain.ShareLink, error) {
	if _, err := uc.Sets.FindByID(ctx, setID, ownerLearnerID); err != nil {
		return nil, sharingapp.ErrSetNotOwned
	}
	return uc.Links.FindBySet(ctx, setID, ownerLearnerID)
}
