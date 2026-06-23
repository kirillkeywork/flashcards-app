package ports_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	libdomain "github.com/flashcards-app/backend/library/domain"
	platformports "github.com/flashcards-app/backend/platform/ports"
	sharingapp "github.com/flashcards-app/backend/sharing/app"
	shareddomain "github.com/flashcards-app/backend/sharing/domain"
	sharingports "github.com/flashcards-app/backend/sharing/ports"
	"github.com/google/uuid"
)

var (
	ownerID = uuid.MustParse("00000000-0000-0000-0000-000000000001")
	setID   = uuid.MustParse("00000000-0000-0000-0000-000000000002")
	linkID  = uuid.MustParse("00000000-0000-0000-0000-000000000003")
)

// ---- fakes ----

type fakeLinkCreator struct {
	result sharingapp.ShareLinkCreated
	err    error
}

func (f *fakeLinkCreator) Execute(_ context.Context, _, _ uuid.UUID) (sharingapp.ShareLinkCreated, error) {
	return f.result, f.err
}

type fakeLinkLister struct {
	links []shareddomain.ShareLink
	err   error
}

func (f *fakeLinkLister) Execute(_ context.Context, _, _ uuid.UUID) ([]shareddomain.ShareLink, error) {
	return f.links, f.err
}

type fakeLinkRevoker struct{ err error }

func (f *fakeLinkRevoker) Execute(_ context.Context, _, _ uuid.UUID) error { return f.err }

type fakeLinkPreviewer struct {
	preview sharingapp.ShareLinkPreview
	err     error
}

func (f *fakeLinkPreviewer) Execute(_ context.Context, _ string) (sharingapp.ShareLinkPreview, error) {
	return f.preview, f.err
}

type fakeForkAccepter struct {
	result sharingapp.ForkResult
	err    error
}

func (f *fakeForkAccepter) Execute(_ context.Context, _ string, _, _, _ uuid.UUID) (sharingapp.ForkResult, error) {
	return f.result, f.err
}

// ---- helpers ----

func newHandler(creator *fakeLinkCreator, lister *fakeLinkLister, revoker *fakeLinkRevoker,
	previewer *fakeLinkPreviewer, accepter *fakeForkAccepter) *sharingports.SharingHandler {
	return &sharingports.SharingHandler{
		CreateLink:  creator,
		ListLinks:   lister,
		RevokeLink:  revoker,
		PreviewLink: previewer,
		AcceptFork:  accepter,
	}
}

func defaultHandler() *sharingports.SharingHandler {
	return newHandler(
		&fakeLinkCreator{result: sharingapp.ShareLinkCreated{LinkID: linkID, PlainToken: "tok123"}},
		&fakeLinkLister{},
		&fakeLinkRevoker{},
		&fakeLinkPreviewer{preview: sharingapp.ShareLinkPreview{SetName: "Go", CardCount: 5}},
		&fakeForkAccepter{result: sharingapp.ForkResult{Set: libdomain.Set{ID: uuid.New()}}},
	)
}

func requestWithOwner(method, target string, body any) *http.Request {
	var buf bytes.Buffer
	if body != nil {
		json.NewEncoder(&buf).Encode(body)
	}
	r := httptest.NewRequest(method, target, &buf)
	r.Header.Set("Content-Type", "application/json")
	ctx := platformports.WithLearnerID(r.Context(), ownerID)
	return r.WithContext(ctx)
}

func serve(handler http.HandlerFunc, r *http.Request) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	handler(w, r)
	return w
}

func assertStatus(t *testing.T, w *httptest.ResponseRecorder, want int) {
	t.Helper()
	if w.Code != want {
		t.Fatalf("expected %d, got %d (body: %s)", want, w.Code, w.Body.String())
	}
}

func assertErrorCode(t *testing.T, w *httptest.ResponseRecorder, want string) {
	t.Helper()
	var body platformports.ErrorBody
	json.NewDecoder(w.Body).Decode(&body)
	if body.Code != want {
		t.Fatalf("expected error code %q, got %q", want, body.Code)
	}
}

// ---- tests ----

func TestSharingHandler_CreateLink_201(t *testing.T) {
	h := defaultHandler()
	r := requestWithOwner("POST", "/api/v1/sets/"+setID.String()+"/share-links", nil)
	r.SetPathValue("set_id", setID.String())
	w := serve(h.HandleCreateShareLink, r)
	assertStatus(t, w, http.StatusCreated)

	var resp map[string]any
	json.NewDecoder(w.Body).Decode(&resp)
	if resp["token"] != "tok123" {
		t.Fatalf("expected token 'tok123', got %v", resp["token"])
	}
}

func TestSharingHandler_CreateLink_404_SetNotOwned(t *testing.T) {
	h := newHandler(
		&fakeLinkCreator{err: sharingapp.ErrSetNotOwned},
		&fakeLinkLister{}, &fakeLinkRevoker{},
		&fakeLinkPreviewer{}, &fakeForkAccepter{},
	)
	r := requestWithOwner("POST", "/api/v1/sets/"+setID.String()+"/share-links", nil)
	r.SetPathValue("set_id", setID.String())
	w := serve(h.HandleCreateShareLink, r)
	assertStatus(t, w, http.StatusNotFound)
	assertErrorCode(t, w, "share.set_not_found")
}

func TestSharingHandler_RevokeLink_204(t *testing.T) {
	h := defaultHandler()
	r := requestWithOwner("DELETE", "/api/v1/sets/"+setID.String()+"/share-links/"+linkID.String(), nil)
	r.SetPathValue("link_id", linkID.String())
	w := serve(h.HandleRevokeShareLink, r)
	assertStatus(t, w, http.StatusNoContent)
}

func TestSharingHandler_RevokeLink_409_AlreadyRevoked(t *testing.T) {
	h := newHandler(
		&fakeLinkCreator{}, &fakeLinkLister{},
		&fakeLinkRevoker{err: sharingapp.ErrAlreadyRevoked},
		&fakeLinkPreviewer{}, &fakeForkAccepter{},
	)
	r := requestWithOwner("DELETE", "/", nil)
	r.SetPathValue("link_id", linkID.String())
	w := serve(h.HandleRevokeShareLink, r)
	assertStatus(t, w, http.StatusConflict)
	assertErrorCode(t, w, "share.already_revoked")
}

// AC-11b: revoked link and invalid token both return 404 with no distinction
func TestSharingHandler_PreviewLink_200_NoAuth(t *testing.T) {
	h := defaultHandler()
	// No auth — just a plain request without learner context
	r := httptest.NewRequest("GET", "/api/v1/share-links/tok123", nil)
	r.SetPathValue("token", "tok123")
	w := httptest.NewRecorder()
	h.HandlePreviewShareLink(w, r)
	assertStatus(t, w, http.StatusOK)

	var resp map[string]any
	json.NewDecoder(w.Body).Decode(&resp)
	if resp["set_name"] != "Go" {
		t.Fatalf("expected set_name 'Go', got %v", resp["set_name"])
	}
}

func TestSharingHandler_PreviewLink_404_Revoked_AC11b(t *testing.T) {
	h := newHandler(
		&fakeLinkCreator{}, &fakeLinkLister{}, &fakeLinkRevoker{},
		&fakeLinkPreviewer{err: sharingapp.ErrLinkUnavailable},
		&fakeForkAccepter{},
	)
	r := httptest.NewRequest("GET", "/api/v1/share-links/revoked", nil)
	r.SetPathValue("token", "revoked")
	w := httptest.NewRecorder()
	h.HandlePreviewShareLink(w, r)
	assertStatus(t, w, http.StatusNotFound)
	assertErrorCode(t, w, "share.token_not_found")
}

func TestSharingHandler_AcceptFork_201(t *testing.T) {
	recipientSetID := uuid.New()
	h := defaultHandler()
	body := map[string]string{"recipient_set_id": recipientSetID.String()}
	r := requestWithOwner("POST", "/api/v1/share-links/tok/accept", body)
	r.Header.Set("Idempotency-Key", uuid.New().String())
	r.SetPathValue("token", "tok")
	w := serve(h.HandleAcceptFork, r)
	assertStatus(t, w, http.StatusCreated)
}

func TestSharingHandler_AcceptFork_404_TokenNotFound(t *testing.T) {
	recipientSetID := uuid.New()
	h := newHandler(
		&fakeLinkCreator{}, &fakeLinkLister{}, &fakeLinkRevoker{},
		&fakeLinkPreviewer{},
		&fakeForkAccepter{err: sharingapp.ErrLinkUnavailable},
	)
	body := map[string]string{"recipient_set_id": recipientSetID.String()}
	r := requestWithOwner("POST", "/api/v1/share-links/bad/accept", body)
	r.Header.Set("Idempotency-Key", uuid.New().String())
	r.SetPathValue("token", "bad")
	w := serve(h.HandleAcceptFork, r)
	assertStatus(t, w, http.StatusNotFound)
	assertErrorCode(t, w, "share.token_not_found")
}
