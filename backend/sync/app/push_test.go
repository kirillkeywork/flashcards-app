package app_test

import (
	"context"
	"sync"
	"testing"
	"time"

	syncapp "github.com/flashcards-app/backend/sync/app"
	libdomain "github.com/flashcards-app/backend/library/domain"
	syncdomain "github.com/flashcards-app/backend/sync/domain"
	"github.com/google/uuid"
)

// ---- fake stores ----

type fakeSetStore struct {
	mu   sync.Mutex
	sets map[uuid.UUID]libdomain.Set
}

func newFakeSetStore() *fakeSetStore { return &fakeSetStore{sets: map[uuid.UUID]libdomain.Set{}} }

func (f *fakeSetStore) Upsert(_ context.Context, s libdomain.Set) error {
	f.mu.Lock(); defer f.mu.Unlock()
	f.sets[s.ID] = s
	return nil
}
func (f *fakeSetStore) Tombstone(_ context.Context, id, _ uuid.UUID, version int64, serverAt time.Time) error {
	f.mu.Lock(); defer f.mu.Unlock()
	s, ok := f.sets[id]
	if !ok { return nil }
	now := time.Now().UTC()
	s.DeletedAt = &now; s.Version = version; s.ServerReceivedAt = serverAt
	f.sets[id] = s
	return nil
}
func (f *fakeSetStore) FindByID(_ context.Context, id, learnerID uuid.UUID) (libdomain.Set, error) {
	f.mu.Lock(); defer f.mu.Unlock()
	s, ok := f.sets[id]
	if !ok || s.LearnerID != learnerID { return libdomain.Set{}, libdomain.ErrSetNotFound }
	return s, nil
}
func (f *fakeSetStore) FindByLearner(_ context.Context, learnerID uuid.UUID, _ *time.Time) ([]libdomain.Set, error) {
	f.mu.Lock(); defer f.mu.Unlock()
	var out []libdomain.Set
	for _, s := range f.sets {
		if s.LearnerID == learnerID { out = append(out, s) }
	}
	return out, nil
}

type fakeCardStore struct {
	mu    sync.Mutex
	cards map[uuid.UUID]libdomain.Card
}

func newFakeCardStore() *fakeCardStore { return &fakeCardStore{cards: map[uuid.UUID]libdomain.Card{}} }

func (f *fakeCardStore) Upsert(_ context.Context, c libdomain.Card) error {
	f.mu.Lock(); defer f.mu.Unlock()
	f.cards[c.ID] = c
	return nil
}
func (f *fakeCardStore) Tombstone(_ context.Context, id, _ uuid.UUID, version int64, serverAt time.Time) error {
	f.mu.Lock(); defer f.mu.Unlock()
	c, ok := f.cards[id]
	if !ok { return nil }
	now := time.Now().UTC()
	c.DeletedAt = &now; c.Version = version; c.ServerReceivedAt = serverAt
	f.cards[id] = c
	return nil
}
func (f *fakeCardStore) FindByID(_ context.Context, id, learnerID uuid.UUID) (libdomain.Card, error) {
	f.mu.Lock(); defer f.mu.Unlock()
	c, ok := f.cards[id]
	if !ok || c.LearnerID != learnerID { return libdomain.Card{}, libdomain.ErrCardNotFound }
	return c, nil
}
func (f *fakeCardStore) FindByLearner(_ context.Context, learnerID uuid.UUID, _ *time.Time) ([]libdomain.Card, error) {
	f.mu.Lock(); defer f.mu.Unlock()
	var out []libdomain.Card
	for _, c := range f.cards {
		if c.LearnerID == learnerID { out = append(out, c) }
	}
	return out, nil
}

type fakeSideStore struct {
	mu    sync.Mutex
	sides map[uuid.UUID]libdomain.Side
}

func newFakeSideStore() *fakeSideStore { return &fakeSideStore{sides: map[uuid.UUID]libdomain.Side{}} }

func (f *fakeSideStore) UpsertBatch(_ context.Context, sides []libdomain.Side) error {
	f.mu.Lock(); defer f.mu.Unlock()
	for _, s := range sides { f.sides[s.ID] = s }
	return nil
}
func (f *fakeSideStore) FindByLearner(_ context.Context, _ uuid.UUID, _ *time.Time) ([]libdomain.Side, error) {
	return nil, nil
}

type fakeReviewMarkStore struct {
	mu    sync.Mutex
	marks []libdomain.ReviewMark
}

func (f *fakeReviewMarkStore) Append(_ context.Context, rm libdomain.ReviewMark) error {
	f.mu.Lock(); defer f.mu.Unlock()
	f.marks = append(f.marks, rm)
	return nil
}
func (f *fakeReviewMarkStore) FindLatestByLearnerCard(_ context.Context, _, _ uuid.UUID) (libdomain.ReviewMark, error) {
	return libdomain.ReviewMark{}, nil
}
func (f *fakeReviewMarkStore) FindByLearner(_ context.Context, _ uuid.UUID, _ *time.Time) ([]libdomain.ReviewMark, error) {
	return nil, nil
}

type fakeProcessed struct {
	mu   sync.Mutex
	done map[uuid.UUID]bool
}

func newFakeProcessed() *fakeProcessed { return &fakeProcessed{done: map[uuid.UUID]bool{}} }

func (f *fakeProcessed) HasBeenProcessed(_ context.Context, id uuid.UUID) (bool, error) {
	f.mu.Lock(); defer f.mu.Unlock()
	return f.done[id], nil
}
func (f *fakeProcessed) MarkProcessed(_ context.Context, id, _ uuid.UUID) error {
	f.mu.Lock(); defer f.mu.Unlock()
	f.done[id] = true
	return nil
}

type fakeConflictCopyStore struct {
	mu     sync.Mutex
	copies []syncdomain.ConflictCopy
}

func (f *fakeConflictCopyStore) Create(_ context.Context, cc syncdomain.ConflictCopy) error {
	f.mu.Lock(); defer f.mu.Unlock()
	f.copies = append(f.copies, cc)
	return nil
}

// ---- helpers ----

func newPush() (*syncapp.PushUseCase, *fakeSetStore, *fakeCardStore, *fakeSideStore, *fakeReviewMarkStore, *fakeProcessed, *fakeConflictCopyStore) {
	sets := newFakeSetStore()
	cards := newFakeCardStore()
	sides := newFakeSideStore()
	rm := &fakeReviewMarkStore{}
	proc := newFakeProcessed()
	cc := &fakeConflictCopyStore{}
	uc := &syncapp.PushUseCase{
		Sets: sets, Cards: cards, Sides: sides,
		ReviewMarks: rm, Processed: proc, ConflictCopies: cc,
	}
	return uc, sets, cards, sides, rm, proc, cc
}

func setMutation(t syncdomain.MutationType, setID uuid.UUID, name string, version int64) syncdomain.Mutation {
	return syncdomain.Mutation{
		ID: uuid.New(), Type: t, SetID: setID, Version: version,
		Payload: syncapp.SetPayload{Name: name},
	}
}

func cardMutation(t syncdomain.MutationType, cardID, setID uuid.UUID, version int64) syncdomain.Mutation {
	return syncdomain.Mutation{
		ID: uuid.New(), Type: t, CardID: cardID, SetID: setID, Version: version,
		Payload: syncapp.CardPayload{
			SetID: setID, Position: 1,
			Sides: []syncapp.SidePayload{
				{ID: uuid.New(), Position: 1, Content: "front"},
				{ID: uuid.New(), Position: 2, Content: "back"},
			},
		},
	}
}

// ---- tests ----

func TestPush_SetCreate_Upserted(t *testing.T) {
	uc, sets, _, _, _, _, _ := newPush()
	learner := uuid.New()
	setID := uuid.New()
	_, err := uc.Execute(context.Background(), learner, []syncdomain.Mutation{
		setMutation(syncdomain.MutationTypeSetCreate, setID, "My Set", 1),
	})
	if err != nil {
		t.Fatal(err)
	}
	s, _ := sets.FindByID(context.Background(), setID, learner)
	if s.Name != "My Set" {
		t.Fatalf("expected set name 'My Set', got %q", s.Name)
	}
}

func TestPush_SetUpdate_UpdatesExisting(t *testing.T) {
	uc, sets, _, _, _, _, _ := newPush()
	learner := uuid.New()
	setID := uuid.New()
	ctx := context.Background()
	sets.Upsert(ctx, libdomain.Set{ID: setID, LearnerID: learner, Name: "Old", Version: 1})
	_, err := uc.Execute(ctx, learner, []syncdomain.Mutation{
		setMutation(syncdomain.MutationTypeSetUpdate, setID, "New", 2),
	})
	if err != nil {
		t.Fatal(err)
	}
	s, _ := sets.FindByID(ctx, setID, learner)
	if s.Name != "New" {
		t.Fatalf("expected 'New', got %q", s.Name)
	}
}

func TestPush_SetDelete_Tombstones(t *testing.T) {
	uc, sets, _, _, _, _, _ := newPush()
	learner := uuid.New()
	setID := uuid.New()
	ctx := context.Background()
	sets.Upsert(ctx, libdomain.Set{ID: setID, LearnerID: learner, Name: "X", Version: 1})
	m := syncdomain.Mutation{
		ID: uuid.New(), Type: syncdomain.MutationTypeSetDelete, SetID: setID, Version: 2,
		Payload: syncapp.SetPayload{},
	}
	_, err := uc.Execute(ctx, learner, []syncdomain.Mutation{m})
	if err != nil {
		t.Fatal(err)
	}
	s, _ := sets.FindByID(ctx, setID, learner)
	if s.DeletedAt == nil {
		t.Fatal("expected set to be tombstoned")
	}
}

func TestPush_CardCreate_UpsertedWithSides(t *testing.T) {
	uc, sets, cards, sides, _, _, _ := newPush()
	learner := uuid.New()
	setID, cardID := uuid.New(), uuid.New()
	ctx := context.Background()
	sets.Upsert(ctx, libdomain.Set{ID: setID, LearnerID: learner, Name: "S", Version: 1})
	_, err := uc.Execute(ctx, learner, []syncdomain.Mutation{
		cardMutation(syncdomain.MutationTypeCardCreate, cardID, setID, 1),
	})
	if err != nil {
		t.Fatal(err)
	}
	c, _ := cards.FindByID(ctx, cardID, learner)
	if c.ID != cardID {
		t.Fatal("card not stored")
	}
	sides.mu.Lock(); sideCount := len(sides.sides); sides.mu.Unlock()
	if sideCount != 2 {
		t.Fatalf("expected 2 sides, got %d", sideCount)
	}
}

func TestPush_CardUpdate_Apply(t *testing.T) {
	uc, sets, cards, _, _, _, _ := newPush()
	learner := uuid.New()
	setID, cardID := uuid.New(), uuid.New()
	ctx := context.Background()
	sets.Upsert(ctx, libdomain.Set{ID: setID, LearnerID: learner, Name: "S", Version: 1})
	// Seed an older card state.
	older := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	cards.Upsert(ctx, libdomain.Card{ID: cardID, SetID: setID, LearnerID: learner, Version: 1, ServerReceivedAt: older})
	_, err := uc.Execute(ctx, learner, []syncdomain.Mutation{
		cardMutation(syncdomain.MutationTypeCardUpdate, cardID, setID, 2),
	})
	if err != nil {
		t.Fatal(err)
	}
	c, _ := cards.FindByID(ctx, cardID, learner)
	if c.Version != 2 {
		t.Fatalf("expected version 2, got %d", c.Version)
	}
}

func TestPush_CardUpdate_TombstoneWinsSkipsEdit(t *testing.T) {
	uc, sets, cards, _, _, _, _ := newPush()
	learner := uuid.New()
	setID, cardID := uuid.New(), uuid.New()
	ctx := context.Background()
	sets.Upsert(ctx, libdomain.Set{ID: setID, LearnerID: learner, Name: "S", Version: 1})
	// Seed a card that's already deleted at a FUTURE time (tombstone wins).
	future := time.Now().UTC().Add(time.Hour)
	now := time.Now().UTC()
	cards.cards[cardID] = libdomain.Card{
		ID: cardID, SetID: setID, LearnerID: learner,
		Version: 5, ServerReceivedAt: future, DeletedAt: &now,
	}
	m := cardMutation(syncdomain.MutationTypeCardUpdate, cardID, setID, 1)
	_, err := uc.Execute(ctx, learner, []syncdomain.Mutation{m})
	if err != nil {
		t.Fatal(err)
	}
	// Card version should remain 5 (tombstone won, edit was skipped).
	c := cards.cards[cardID]
	if c.Version != 5 {
		t.Fatalf("expected version 5 (tombstone wins), got %d", c.Version)
	}
}

func TestPush_CardUpdate_ConflictCopyCreated(t *testing.T) {
	uc, sets, cards, _, _, _, cc := newPush()
	learner := uuid.New()
	setID, cardID := uuid.New(), uuid.New()
	ctx := context.Background()
	sets.Upsert(ctx, libdomain.Set{ID: setID, LearnerID: learner, Name: "S", Version: 1})
	// Seed a card with the same serverAt that the processor will assign (simulating concurrent edit).
	// We achieve HasConcurrentEdit by seeding with the current batch's serverAt.
	// The push use-case sets serverAt = time.Now(), so we pre-store a card with
	// an older time but force the HasConcurrentEdit path by having the card already
	// processed at the SAME timestamp.  We can't predict the exact serverAt, so
	// we store the card first with a placeholder, then rely on the processor setting
	// HasConcurrentEdit when stored.ServerReceivedAt.Equal(batchServerAt).
	// Instead, we directly seed the card with a known older time and mark HasConcurrentEdit
	// via a second mutation in the same batch that updates it first.
	older := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	cards.Upsert(ctx, libdomain.Card{ID: cardID, SetID: setID, LearnerID: learner, Version: 1, ServerReceivedAt: older})

	// First mutation upserts the card (Apply).
	m1 := cardMutation(syncdomain.MutationTypeCardUpdate, cardID, setID, 2)
	// Second mutation in same batch with higher version: card now has batch's serverAt → HasConcurrentEdit.
	m2 := cardMutation(syncdomain.MutationTypeCardUpdate, cardID, setID, 3)

	conflictIDs, err := uc.Execute(ctx, learner, []syncdomain.Mutation{m1, m2})
	if err != nil {
		t.Fatal(err)
	}
	// m2 sees the card updated by m1 with the same serverAt → HasConcurrentEdit → ConflictApply.
	if len(conflictIDs) == 0 {
		t.Fatal("expected a conflict copy to be created")
	}
	cc.mu.Lock(); n := len(cc.copies); cc.mu.Unlock()
	if n == 0 {
		t.Fatal("expected conflict copy in store")
	}
}

func TestPush_CardDelete_Tombstones(t *testing.T) {
	uc, sets, cards, _, _, _, _ := newPush()
	learner := uuid.New()
	setID, cardID := uuid.New(), uuid.New()
	ctx := context.Background()
	sets.Upsert(ctx, libdomain.Set{ID: setID, LearnerID: learner, Name: "S", Version: 1})
	older := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	cards.Upsert(ctx, libdomain.Card{ID: cardID, SetID: setID, LearnerID: learner, Version: 1, ServerReceivedAt: older})
	m := syncdomain.Mutation{
		ID: uuid.New(), Type: syncdomain.MutationTypeCardDelete, CardID: cardID, SetID: setID, Version: 2,
		Payload: syncapp.CardPayload{},
	}
	_, err := uc.Execute(ctx, learner, []syncdomain.Mutation{m})
	if err != nil {
		t.Fatal(err)
	}
	c := cards.cards[cardID]
	if c.DeletedAt == nil {
		t.Fatal("expected card to be tombstoned")
	}
}

func TestPush_ReviewMarkCreate_Appended(t *testing.T) {
	uc, sets, cards, _, rm, _, _ := newPush()
	learner := uuid.New()
	setID, cardID := uuid.New(), uuid.New()
	ctx := context.Background()
	sets.Upsert(ctx, libdomain.Set{ID: setID, LearnerID: learner, Name: "S", Version: 1})
	cards.Upsert(ctx, libdomain.Card{ID: cardID, SetID: setID, LearnerID: learner, Version: 1})
	m := syncdomain.Mutation{
		ID: uuid.New(), Type: syncdomain.MutationTypeReviewMarkCreate, CardID: cardID, Version: 1,
		Payload: syncapp.ReviewMarkPayload{Known: true},
	}
	_, err := uc.Execute(ctx, learner, []syncdomain.Mutation{m})
	if err != nil {
		t.Fatal(err)
	}
	rm.mu.Lock(); n := len(rm.marks); rm.mu.Unlock()
	if n != 1 || !rm.marks[0].Known {
		t.Fatalf("expected 1 review mark with Known=true, got %d marks", n)
	}
}

func TestPush_Idempotency_DuplicateMutationSkipped(t *testing.T) {
	uc, sets, _, _, _, proc, _ := newPush()
	learner := uuid.New()
	setID := uuid.New()
	ctx := context.Background()
	m := setMutation(syncdomain.MutationTypeSetCreate, setID, "S", 1)
	// First call.
	uc.Execute(ctx, learner, []syncdomain.Mutation{m})
	// Mutate name in payload; second call with same ID should be skipped.
	m.Payload = syncapp.SetPayload{Name: "Changed"}
	_, err := uc.Execute(ctx, learner, []syncdomain.Mutation{m})
	if err != nil {
		t.Fatal(err)
	}
	// Set name should still be the original (idempotent replay skipped the second mutation).
	s, _ := sets.FindByID(ctx, setID, learner)
	if s.Name != "S" {
		t.Fatalf("expected original name 'S', got %q (idempotency broken)", s.Name)
	}
	proc.mu.Lock(); processed := proc.done[m.ID]; proc.mu.Unlock()
	if !processed {
		t.Fatal("mutation should be marked processed")
	}
}

func TestPush_CrossAccount_SetUpdateRejected(t *testing.T) {
	uc, sets, _, _, _, _, _ := newPush()
	learnerA, learnerB := uuid.New(), uuid.New()
	setID := uuid.New()
	ctx := context.Background()
	sets.Upsert(ctx, libdomain.Set{ID: setID, LearnerID: learnerA, Name: "A's set", Version: 1})
	// learnerB tries to update learnerA's set.
	_, err := uc.Execute(ctx, learnerB, []syncdomain.Mutation{
		setMutation(syncdomain.MutationTypeSetUpdate, setID, "stolen", 2),
	})
	if err != syncapp.ErrNotOwned {
		t.Fatalf("expected ErrNotOwned (no existence signal), got %v", err)
	}
}

func TestPush_CrossAccount_CardUpdateRejected(t *testing.T) {
	uc, sets, cards, _, _, _, _ := newPush()
	learnerA, learnerB := uuid.New(), uuid.New()
	setID, cardID := uuid.New(), uuid.New()
	ctx := context.Background()
	sets.Upsert(ctx, libdomain.Set{ID: setID, LearnerID: learnerA, Name: "S", Version: 1})
	cards.Upsert(ctx, libdomain.Card{ID: cardID, SetID: setID, LearnerID: learnerA, Version: 1})
	_, err := uc.Execute(ctx, learnerB, []syncdomain.Mutation{
		cardMutation(syncdomain.MutationTypeCardUpdate, cardID, setID, 2),
	})
	if err != syncapp.ErrNotOwned {
		t.Fatalf("expected ErrNotOwned, got %v", err)
	}
}
