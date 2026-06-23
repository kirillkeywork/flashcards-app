package ports

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	platformports "github.com/flashcards-app/backend/platform/ports"
	syncapp "github.com/flashcards-app/backend/sync/app"
	syncdomain "github.com/flashcards-app/backend/sync/domain"
	"github.com/google/uuid"
)

// ---- use-case interfaces ----

type pusher interface {
	Execute(ctx context.Context, learnerID uuid.UUID, mutations []syncdomain.Mutation) ([]syncapp.MutationResult, error)
}

type puller interface {
	Execute(ctx context.Context, learnerID uuid.UUID, since *time.Time) (syncapp.SyncSnapshot, error)
}

// SyncHandler groups the /sync/push and /sync/pull HTTP handlers.
type SyncHandler struct {
	Push pusher
	Pull puller
}

// ---- wire types: push request ----

type pushRequest struct {
	Mutations               []wireMutation `json:"mutations"`
	AcknowledgedConflictIDs []uuid.UUID    `json:"acknowledged_conflict_ids"`
}

type wireMutation struct {
	ID         uuid.UUID       `json:"id"`
	Type       string          `json:"type"`
	OccurredAt time.Time       `json:"occurred_at"`
	Payload    json.RawMessage `json:"payload"`
}

// Payload shapes — discriminated by mutation type.
type wireSetPayload struct {
	SetID   uuid.UUID `json:"set_id"`
	Name    string    `json:"name"`
	Version int64     `json:"version"`
}

type wireCardPayload struct {
	CardID   uuid.UUID        `json:"card_id"`
	SetID    uuid.UUID        `json:"set_id"`
	Position int              `json:"position"`
	Version  int64            `json:"version"`
	Sides    []wireSideInput  `json:"sides"`
}

type wireSideInput struct {
	ID       uuid.UUID `json:"id"`
	Position int       `json:"position"`
	Content  string    `json:"content"`
}

type wireReviewMarkPayload struct {
	MarkID uuid.UUID `json:"mark_id"`
	CardID uuid.UUID `json:"card_id"`
	Known  bool      `json:"known"`
}

// ---- wire types: push response ----

type pushResponse struct {
	Results       []mutationResultJSON `json:"results"`
	ConflictCopies []conflictCopyJSON  `json:"conflict_copies"`
}

type mutationResultJSON struct {
	MutationID      uuid.UUID        `json:"mutation_id"`
	Status          string           `json:"status"`
	ValidationError *validationErrJSON `json:"validation_error"`
}

type validationErrJSON struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type conflictCopyJSON struct {
	ID          uuid.UUID `json:"id"`
	CardID      uuid.UUID `json:"card_id"`
	LearnerID   uuid.UUID `json:"learner_id"`
	CardVersion int64     `json:"card_version"`
	PurgeAfter  time.Time `json:"purge_after"`
}

// ---- wire types: pull response ----

type pullResponse struct {
	Sets           []setJSON           `json:"sets"`
	Cards          []cardJSON          `json:"cards"`
	Sides          []sideJSON          `json:"sides"`
	ConflictCopies []conflictCopyJSON  `json:"conflict_copies"`
	SyncedAt       time.Time           `json:"synced_at"`
}

type setJSON struct {
	ID               uuid.UUID  `json:"id"`
	LearnerID        uuid.UUID  `json:"learner_id"`
	Name             string     `json:"name"`
	Version          int64      `json:"version"`
	DeletedAt        *time.Time `json:"deleted_at"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
}

type cardJSON struct {
	ID               uuid.UUID  `json:"id"`
	SetID            uuid.UUID  `json:"set_id"`
	LearnerID        uuid.UUID  `json:"learner_id"`
	Position         int        `json:"position"`
	Version          int64      `json:"version"`
	DeletedAt        *time.Time `json:"deleted_at"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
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

func (h *SyncHandler) HandlePush(w http.ResponseWriter, r *http.Request) {
	learnerID, ok := platformports.LearnerIDFromContext(r.Context())
	if !ok {
		platformports.ErrUnauthenticated(w)
		return
	}

	var req pushRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		platformports.WriteError(w, http.StatusUnprocessableEntity, "sync.invalid_mutation", "Request body is malformed.")
		return
	}

	mutations, err := parseMutations(req.Mutations)
	if err != nil {
		platformports.WriteError(w, http.StatusUnprocessableEntity, "sync.invalid_mutation", err.Error())
		return
	}

	results, err := h.Push.Execute(r.Context(), learnerID, mutations)
	if err != nil {
		platformports.WriteError(w, http.StatusInternalServerError, "internal", "Unexpected error.")
		return
	}

	resp := buildPushResponse(results)
	platformports.WriteJSON(w, http.StatusOK, resp)
}

func (h *SyncHandler) HandlePull(w http.ResponseWriter, r *http.Request) {
	learnerID, ok := platformports.LearnerIDFromContext(r.Context())
	if !ok {
		platformports.ErrUnauthenticated(w)
		return
	}

	var since *time.Time
	if s := r.URL.Query().Get("since"); s != "" {
		t, err := time.Parse(time.RFC3339, s)
		if err != nil {
			platformports.WriteError(w, http.StatusBadRequest, "invalid_param", "since must be an ISO-8601 timestamp.")
			return
		}
		since = &t
	}

	snap, err := h.Pull.Execute(r.Context(), learnerID, since)
	if err != nil {
		platformports.WriteError(w, http.StatusInternalServerError, "internal", "Unexpected error.")
		return
	}

	resp := pullResponse{SyncedAt: snap.SyncedAt}
	for _, s := range snap.Sets {
		resp.Sets = append(resp.Sets, setJSON{
			ID: s.ID, LearnerID: s.LearnerID, Name: s.Name,
			Version: s.Version, DeletedAt: s.DeletedAt,
			CreatedAt: s.CreatedAt, UpdatedAt: s.UpdatedAt,
		})
	}
	for _, c := range snap.Cards {
		resp.Cards = append(resp.Cards, cardJSON{
			ID: c.ID, SetID: c.SetID, LearnerID: c.LearnerID,
			Position: c.Position, Version: c.Version, DeletedAt: c.DeletedAt,
			CreatedAt: c.CreatedAt, UpdatedAt: c.UpdatedAt,
		})
	}
	for _, s := range snap.Sides {
		resp.Sides = append(resp.Sides, sideJSON{
			ID: s.ID, CardID: s.CardID, Position: s.Position, Content: s.Content,
			CreatedAt: s.CreatedAt, UpdatedAt: s.UpdatedAt,
		})
	}
	for _, cc := range snap.ConflictCopies {
		resp.ConflictCopies = append(resp.ConflictCopies, conflictCopyJSON{
			ID: cc.ID, CardID: cc.CardID, LearnerID: cc.LearnerID,
			CardVersion: cc.CardVersion, PurgeAfter: cc.PurgeAfter,
		})
	}
	if resp.Sets == nil { resp.Sets = []setJSON{} }
	if resp.Cards == nil { resp.Cards = []cardJSON{} }
	if resp.Sides == nil { resp.Sides = []sideJSON{} }
	if resp.ConflictCopies == nil { resp.ConflictCopies = []conflictCopyJSON{} }

	platformports.WriteJSON(w, http.StatusOK, resp)
}

// ---- helpers ----

func parseMutations(wires []wireMutation) ([]syncdomain.Mutation, error) {
	out := make([]syncdomain.Mutation, len(wires))
	for i, wm := range wires {
		m := syncdomain.Mutation{
			ID:   wm.ID,
			Type: syncdomain.MutationType(wm.Type),
		}
		switch m.Type {
		case syncdomain.MutationTypeSetCreate, syncdomain.MutationTypeSetUpdate:
			var p wireSetPayload
			if err := json.Unmarshal(wm.Payload, &p); err != nil {
				return nil, errInvalidPayload(wm.Type)
			}
			m.SetID = p.SetID
			m.Version = p.Version
			m.Payload = syncapp.SetPayload{Name: p.Name}

		case syncdomain.MutationTypeSetDelete:
			var p wireSetPayload
			if err := json.Unmarshal(wm.Payload, &p); err != nil {
				return nil, errInvalidPayload(wm.Type)
			}
			m.SetID = p.SetID
			m.Version = p.Version
			m.Payload = syncapp.SetPayload{}

		case syncdomain.MutationTypeCardCreate, syncdomain.MutationTypeCardUpdate:
			var p wireCardPayload
			if err := json.Unmarshal(wm.Payload, &p); err != nil {
				return nil, errInvalidPayload(wm.Type)
			}
			m.CardID = p.CardID
			m.SetID = p.SetID
			m.Version = p.Version
			sides := make([]syncapp.SidePayload, len(p.Sides))
			for j, s := range p.Sides {
				sides[j] = syncapp.SidePayload{ID: s.ID, Position: s.Position, Content: s.Content}
			}
			m.Payload = syncapp.CardPayload{SetID: p.SetID, Position: p.Position, Sides: sides}

		case syncdomain.MutationTypeCardDelete:
			var p wireCardPayload
			if err := json.Unmarshal(wm.Payload, &p); err != nil {
				return nil, errInvalidPayload(wm.Type)
			}
			m.CardID = p.CardID
			m.SetID = p.SetID
			m.Version = p.Version
			m.Payload = syncapp.CardPayload{SetID: p.SetID}

		case syncdomain.MutationTypeReviewMarkCreate:
			var p wireReviewMarkPayload
			if err := json.Unmarshal(wm.Payload, &p); err != nil {
				return nil, errInvalidPayload(wm.Type)
			}
			m.ID = p.MarkID
			m.CardID = p.CardID
			m.Payload = syncapp.ReviewMarkPayload{Known: p.Known}

		default:
			return nil, errors.New("unrecognised mutation type: " + wm.Type)
		}
		out[i] = m
	}
	return out, nil
}

func errInvalidPayload(t string) error {
	return errors.New("payload missing required fields for mutation type: " + t)
}

func buildPushResponse(results []syncapp.MutationResult) pushResponse {
	resp := pushResponse{
		Results:       make([]mutationResultJSON, len(results)),
		ConflictCopies: []conflictCopyJSON{},
	}
	for i, r := range results {
		rj := mutationResultJSON{
			MutationID: r.MutationID,
			Status:     string(r.Status),
		}
		if r.Status == syncapp.StatusRejectedValidation {
			rj.ValidationError = &validationErrJSON{
				Code:    r.ValidationCode,
				Message: validationMessage(r.ValidationCode),
			}
		}
		resp.Results[i] = rj
	}
	return resp
}

func validationMessage(code string) string {
	switch code {
	case "set.name_blank":
		return "Set name must not be blank."
	case "card.all_sides_blank":
		return "At least one card side must have content."
	default:
		return "Validation failed."
	}
}
