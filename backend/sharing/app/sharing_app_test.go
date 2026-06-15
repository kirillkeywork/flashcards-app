package app_test

import (
	"context"
	"sync"
	"testing"

	sharingapp "github.com/flashcards-app/backend/sharing/app"
	libdomain "github.com/flashcards-app/backend/library/domain"
	shareddomain "github.com/flashcards-app/backend/sharing/domain"
	shareinfra "github.com/flashcards-app/backend/sharing/infra"
	"github.com/google/uuid"
)

// ---- fakes ----

type fakeShareLinkStore struct {
	mu    sync.Mutex
	byID  map[uuid.UUID]shareddomain.ShareLink
	byHash map[string]shareddomain.ShareLink
}

func newFakeLinkStore() *fakeShareLinkStore {
	return &fakeShareLinkStore{
		byID:   make(map[uuid.UUID]shareddomain.ShareLink),
		byHash: make(map[string]shareddomain.ShareLink),
	}
}

func (f *fakeShareLinkStore) Create(_ context.Context, link shareddomain.ShareLink) error {
	f.mu.Lock(); defer f.mu.Unlock()
	f.byID[link.ID] = link
	f.byHash[link.TokenHash] = link
	return nil
}

func (f *fakeShareLinkStore) FindByTokenHash(_ context.Context, hash string) (shareddomain.ShareLink, error) {
	f.mu.Lock(); defer f.mu.Unlock()
	l, ok := f.byHash[hash]
	if !ok { return shareddomain.ShareLink{}, shareddomain.ErrTokenNotFound }
	return l, nil
}

func (f *fakeShareLinkStore) FindBySet(_ context.Context, setID, ownerID uuid.UUID) ([]shareddomain.ShareLink, error) {
	f.mu.Lock(); defer f.mu.Unlock()
	var out []shareddomain.ShareLink
	for _, l := range f.byID {
		if l.SetID == setID && l.OwnerLearnerID == ownerID { out = append(out, l) }
	}
	return out, nil
}

func (f *fakeShareLinkStore) Revoke(_ context.Context, id, ownerID uuid.UUID) error {
	f.mu.Lock(); defer f.mu.Unlock()
	l, ok := f.byID[id]
	if !ok || l.OwnerLearnerID != ownerID { return shareinfra.ErrShareLinkNotFound }
	if l.Status == "revoked" { return shareddomain.ErrAlreadyRevoked }
	oldHash := l.TokenHash
	if err := l.Revoke(); err != nil { return err }
	f.byID[id] = l
	f.byHash[oldHash] = l
	return nil
}

type fakeSetReader struct {
	mu   sync.Mutex
	sets map[uuid.UUID]libdomain.Set
}

func newFakeSetReader() *fakeSetReader { return &fakeSetReader{sets: map[uuid.UUID]libdomain.Set{}} }

func (f *fakeSetReader) put(s libdomain.Set) { f.mu.Lock(); f.sets[s.ID] = s; f.mu.Unlock() }

func (f *fakeSetReader) FindByID(_ context.Context, id, learnerID uuid.UUID) (libdomain.Set, error) {
	f.mu.Lock(); defer f.mu.Unlock()
	s, ok := f.sets[id]
	if !ok || s.LearnerID != learnerID { return libdomain.Set{}, libdomain.ErrSetNotFound }
	return s, nil
}

type fakeCardReader struct {
	mu    sync.Mutex
	cards map[uuid.UUID][]libdomain.Card // keyed by setID
}

func newFakeCardReader() *fakeCardReader { return &fakeCardReader{cards: map[uuid.UUID][]libdomain.Card{}} }

func (f *fakeCardReader) putCard(c libdomain.Card) {
	f.mu.Lock(); defer f.mu.Unlock()
	f.cards[c.SetID] = append(f.cards[c.SetID], c)
}

func (f *fakeCardReader) FindBySet(_ context.Context, setID, _ uuid.UUID) ([]libdomain.Card, error) {
	f.mu.Lock(); defer f.mu.Unlock()
	return f.cards[setID], nil
}

type fakeForker struct {
	mu      sync.Mutex
	calls   int
	lastSpec shareddomain.ForkSpec
}

func (f *fakeForker) Execute(_ context.Context, spec shareddomain.ForkSpec, _, _ uuid.UUID) (libdomain.Set, []libdomain.Card, []libdomain.Side, error) {
	f.mu.Lock(); defer f.mu.Unlock()
	f.calls++
	f.lastSpec = spec
	set := libdomain.Set{ID: spec.NewSetID, LearnerID: spec.RecipientID, Name: "Forked"}
	return set, nil, nil, nil
}

type fakeIdempotencyStore struct {
	mu    sync.Mutex
	cache map[uuid.UUID]sharingapp.ForkResult
}

func newFakeIdempotencyStore() *fakeIdempotencyStore {
	return &fakeIdempotencyStore{cache: map[uuid.UUID]sharingapp.ForkResult{}}
}

func (f *fakeIdempotencyStore) Load(_ context.Context, key uuid.UUID) (sharingapp.ForkResult, bool, error) {
	f.mu.Lock(); defer f.mu.Unlock()
	r, ok := f.cache[key]
	return r, ok, nil
}

func (f *fakeIdempotencyStore) Store(_ context.Context, key uuid.UUID, result sharingapp.ForkResult) error {
	f.mu.Lock(); defer f.mu.Unlock()
	f.cache[key] = result
	return nil
}

// ---- helpers ----

func buildSuite() (
	*sharingapp.CreateShareLinkUseCase,
	*sharingapp.RevokeShareLinkUseCase,
	*sharingapp.PreviewShareLinkUseCase,
	*sharingapp.AcceptForkUseCase,
	*fakeShareLinkStore,
	*fakeSetReader,
	*fakeCardReader,
	*fakeForker,
) {
	links := newFakeLinkStore()
	sets := newFakeSetReader()
	cards := newFakeCardReader()
	forker := &fakeForker{}
	idempotency := newFakeIdempotencyStore()

	create := &sharingapp.CreateShareLinkUseCase{Sets: sets, Links: links}
	revoke := &sharingapp.RevokeShareLinkUseCase{Links: links}
	preview := &sharingapp.PreviewShareLinkUseCase{Links: links, Sets: sets, Cards: cards}
	accept := &sharingapp.AcceptForkUseCase{Links: links, Cards: cards, Fork: forker, Idempotency: idempotency}
	return create, revoke, preview, accept, links, sets, cards, forker
}

// ---- tests ----

func TestCreatePreviewAccept_ProducesIndependentCopy(t *testing.T) {
	create, _, preview, accept, _, sets, cards, forker := buildSuite()
	owner, recipient := uuid.New(), uuid.New()
	setID := uuid.New()
	ctx := context.Background()

	sets.put(libdomain.Set{ID: setID, LearnerID: owner, Name: "Source"})
	cards.putCard(libdomain.Card{ID: uuid.New(), SetID: setID, LearnerID: owner, Version: 1})
	cards.putCard(libdomain.Card{ID: uuid.New(), SetID: setID, LearnerID: owner, Version: 1})

	created, err := create.Execute(ctx, owner, setID)
	if err != nil {
		t.Fatalf("CreateShareLink: %v", err)
	}
	if created.PlainToken == "" {
		t.Fatal("plain token must not be empty")
	}

	pv, err := preview.Execute(ctx, created.PlainToken)
	if err != nil {
		t.Fatalf("PreviewShareLink: %v", err)
	}
	if pv.SetName != "Source" || pv.CardCount != 2 {
		t.Fatalf("unexpected preview: %+v", pv)
	}

	recipientSetID := uuid.New()
	idempotencyKey := uuid.New()
	result, err := accept.Execute(ctx, created.PlainToken, recipient, recipientSetID, idempotencyKey)
	if err != nil {
		t.Fatalf("AcceptFork: %v", err)
	}
	if result.Set.ID != recipientSetID {
		t.Fatalf("expected recipient set ID %v, got %v", recipientSetID, result.Set.ID)
	}
	forker.mu.Lock(); n := forker.calls; forker.mu.Unlock()
	if n != 1 {
		t.Fatalf("expected 1 fork call, got %d", n)
	}
}

func TestRevoke_PreviewReturnsErrLinkUnavailable(t *testing.T) {
	create, revoke, preview, _, _, sets, _, _ := buildSuite()
	owner := uuid.New()
	setID := uuid.New()
	ctx := context.Background()
	sets.put(libdomain.Set{ID: setID, LearnerID: owner, Name: "S"})

	created, _ := create.Execute(ctx, owner, setID)

	if err := revoke.Execute(ctx, owner, created.LinkID); err != nil {
		t.Fatalf("Revoke: %v", err)
	}

	_, err := preview.Execute(ctx, created.PlainToken)
	if err != sharingapp.ErrLinkUnavailable {
		t.Fatalf("expected ErrLinkUnavailable after revoke, got %v", err)
	}
}

func TestRevoke_AlreadyRevoked_ReturnsError(t *testing.T) {
	create, revoke, _, _, _, sets, _, _ := buildSuite()
	owner := uuid.New()
	setID := uuid.New()
	ctx := context.Background()
	sets.put(libdomain.Set{ID: setID, LearnerID: owner, Name: "S"})
	created, _ := create.Execute(ctx, owner, setID)
	revoke.Execute(ctx, owner, created.LinkID)
	if err := revoke.Execute(ctx, owner, created.LinkID); err != sharingapp.ErrAlreadyRevoked {
		t.Fatalf("expected ErrAlreadyRevoked, got %v", err)
	}
}

func TestAcceptFork_Idempotent_OnRepeatedKey(t *testing.T) {
	create, _, _, accept, _, sets, cards, forker := buildSuite()
	owner, recipient := uuid.New(), uuid.New()
	setID := uuid.New()
	ctx := context.Background()
	sets.put(libdomain.Set{ID: setID, LearnerID: owner, Name: "S"})
	cards.putCard(libdomain.Card{ID: uuid.New(), SetID: setID, LearnerID: owner, Version: 1})

	created, _ := create.Execute(ctx, owner, setID)
	recipientSetID := uuid.New()
	key := uuid.New()

	r1, err := accept.Execute(ctx, created.PlainToken, recipient, recipientSetID, key)
	if err != nil {
		t.Fatal(err)
	}
	r2, err := accept.Execute(ctx, created.PlainToken, recipient, recipientSetID, key)
	if err != nil {
		t.Fatal(err)
	}
	if r1.Set.ID != r2.Set.ID {
		t.Fatal("idempotent calls must return the same Set ID")
	}
	forker.mu.Lock(); n := forker.calls; forker.mu.Unlock()
	if n != 1 {
		t.Fatalf("expected exactly 1 fork call (idempotency), got %d", n)
	}
}

func TestAcceptFork_RevokedToken_ReturnsErrLinkUnavailable(t *testing.T) {
	create, revoke, _, accept, _, sets, cards, _ := buildSuite()
	owner, recipient := uuid.New(), uuid.New()
	setID := uuid.New()
	ctx := context.Background()
	sets.put(libdomain.Set{ID: setID, LearnerID: owner, Name: "S"})
	cards.putCard(libdomain.Card{ID: uuid.New(), SetID: setID, LearnerID: owner, Version: 1})

	created, _ := create.Execute(ctx, owner, setID)
	revoke.Execute(ctx, owner, created.LinkID)

	_, err := accept.Execute(ctx, created.PlainToken, recipient, uuid.New(), uuid.New())
	if err != sharingapp.ErrLinkUnavailable {
		t.Fatalf("expected ErrLinkUnavailable, got %v", err)
	}
}

func TestCreateShareLink_WrongOwner_ReturnsErrSetNotOwned(t *testing.T) {
	create, _, _, _, _, sets, _, _ := buildSuite()
	owner, attacker := uuid.New(), uuid.New()
	setID := uuid.New()
	ctx := context.Background()
	sets.put(libdomain.Set{ID: setID, LearnerID: owner, Name: "S"})
	_, err := create.Execute(ctx, attacker, setID)
	if err != sharingapp.ErrSetNotOwned {
		t.Fatalf("expected ErrSetNotOwned, got %v", err)
	}
}
