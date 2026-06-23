package ports_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	platformports "github.com/flashcards-app/backend/platform/ports"
	syncapp "github.com/flashcards-app/backend/sync/app"
	syncports "github.com/flashcards-app/backend/sync/ports"
	syncdomain "github.com/flashcards-app/backend/sync/domain"
	"github.com/google/uuid"
)

var testLearnerID = uuid.MustParse("00000000-0000-0000-0000-000000000001")

// ---- fakes ----

type fakePusher struct {
	results []syncapp.MutationResult
	err     error
}

func (f *fakePusher) Execute(_ context.Context, _ uuid.UUID, muts []syncdomain.Mutation) ([]syncapp.MutationResult, error) {
	if f.err != nil { return nil, f.err }
	res := make([]syncapp.MutationResult, len(muts))
	for i, m := range muts {
		if i < len(f.results) {
			res[i] = f.results[i]
		} else {
			res[i] = syncapp.MutationResult{MutationID: m.ID, Status: syncapp.StatusApplied}
		}
	}
	return res, nil
}

type fakePuller struct{ err error }

func (f *fakePuller) Execute(_ context.Context, _ uuid.UUID, _ *time.Time) (syncapp.SyncSnapshot, error) {
	if f.err != nil { return syncapp.SyncSnapshot{}, f.err }
	return syncapp.SyncSnapshot{SyncedAt: time.Now().UTC()}, nil
}

// ---- helpers ----

func withAuth(handler http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := platformports.WithLearnerID(r.Context(), testLearnerID)
		handler(w, r.WithContext(ctx))
	}
}

func postJSON(t *testing.T, handler http.HandlerFunc, body any) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	json.NewEncoder(&buf).Encode(body)
	req := httptest.NewRequest("POST", "/", &buf)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	handler(w, req)
	return w
}

func assertCode(t *testing.T, w *httptest.ResponseRecorder, want int) {
	t.Helper()
	if w.Code != want {
		t.Fatalf("expected status %d, got %d (body: %s)", want, w.Code, w.Body.String())
	}
}

// ---- tests ----

func TestSyncHandler_Push_200_Applied(t *testing.T) {
	h := &syncports.SyncHandler{Push: &fakePusher{}, Pull: &fakePuller{}}
	setID := uuid.New()
	payload, _ := json.Marshal(map[string]any{
		"set_id": setID.String(), "name": "Test Set", "version": 1,
	})
	body := map[string]any{
		"mutations": []map[string]any{
			{
				"id":          uuid.New().String(),
				"type":        "set.create",
				"occurred_at": time.Now().Format(time.RFC3339),
				"payload":     json.RawMessage(payload),
			},
		},
	}
	w := postJSON(t, withAuth(h.HandlePush), body)
	assertCode(t, w, http.StatusOK)

	var resp map[string]any
	json.NewDecoder(w.Body).Decode(&resp)
	results, _ := resp["results"].([]any)
	if len(results) != 1 {
		t.Fatalf("expected 1 result, got %d", len(results))
	}
	r := results[0].(map[string]any)
	if r["status"] != "applied" {
		t.Fatalf("expected status 'applied', got %v", r["status"])
	}
}

func TestSyncHandler_Push_401_NoAuth(t *testing.T) {
	h := &syncports.SyncHandler{Push: &fakePusher{}, Pull: &fakePuller{}}
	req := httptest.NewRequest("POST", "/", bytes.NewBufferString(`{"mutations":[]}`))
	w := httptest.NewRecorder()
	h.HandlePush(w, req)
	assertCode(t, w, http.StatusUnauthorized)
}

func TestSyncHandler_Push_422_UnknownMutationType(t *testing.T) {
	h := &syncports.SyncHandler{Push: &fakePusher{}, Pull: &fakePuller{}}
	payload, _ := json.Marshal(map[string]any{"set_id": uuid.New().String()})
	body := map[string]any{
		"mutations": []map[string]any{
			{
				"id":          uuid.New().String(),
				"type":        "unknown.type",
				"occurred_at": time.Now().Format(time.RFC3339),
				"payload":     json.RawMessage(payload),
			},
		},
	}
	w := postJSON(t, withAuth(h.HandlePush), body)
	assertCode(t, w, http.StatusUnprocessableEntity)

	var errBody platformports.ErrorBody
	json.NewDecoder(w.Body).Decode(&errBody)
	if errBody.Code != "sync.invalid_mutation" {
		t.Fatalf("expected 'sync.invalid_mutation', got %q", errBody.Code)
	}
}

func TestSyncHandler_Pull_200(t *testing.T) {
	h := &syncports.SyncHandler{Push: &fakePusher{}, Pull: &fakePuller{}}
	req := httptest.NewRequest("GET", "/api/v1/sync/pull", nil)
	ctx := platformports.WithLearnerID(req.Context(), testLearnerID)
	req = req.WithContext(ctx)
	w := httptest.NewRecorder()
	h.HandlePull(w, req)
	assertCode(t, w, http.StatusOK)

	var resp map[string]any
	json.NewDecoder(w.Body).Decode(&resp)
	if _, ok := resp["synced_at"]; !ok {
		t.Fatal("response must include synced_at")
	}
}

func TestSyncHandler_Pull_401_NoAuth(t *testing.T) {
	h := &syncports.SyncHandler{Push: &fakePusher{}, Pull: &fakePuller{}}
	req := httptest.NewRequest("GET", "/api/v1/sync/pull", nil)
	w := httptest.NewRecorder()
	h.HandlePull(w, req)
	assertCode(t, w, http.StatusUnauthorized)
}
