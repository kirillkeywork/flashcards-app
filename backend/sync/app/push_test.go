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
func (f *fakeSetStore) FindByIDAnyLearner(_ context.Context, id uuid.UUID) (libdomain.Set, error) {
	f.mu.Lock(); defer f.mu.Unlock()
	s, ok := f.sets[id]
	if !ok { return libdomain.Set{}, libdomain.ErrSetNotFound }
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
	for _, s := range sides {
		// Mirror the real UNIQUE (card_id, position) ON CONFLICT DO UPDATE: a new
		// edit at the same (card, position) replaces the prior side, it does not
		// accumulate. Without this the snapshot would contain stale duplicates.
		for id, existing := range f.sides {
			if existing.CardID == s.CardID && existing.Position == s.Position {
				delete(f.sides, id)
			}
		}
		f.sides[s.ID] = s
	}
	return nil
}
func (f *fakeSideStore) FindByCard(_ context.Context, cardID uuid.UUID) ([]libdomain.Side, error) {
	f.mu.Lock(); defer f.mu.Unlock()
	var out []libdomain.Side
	for _, s := range f.sides {
		if s.CardID == cardID { out = append(out, s) }
	}
	return out, nil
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
func (f *fakeConflictCopyStore) FindByLearner(_ context.Context, _ uuid.UUID) ([]syncdomain.ConflictCopy, error) {
	f.mu.Lock(); defer f.mu.Unlock()
	return f.copies, nil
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

func cardUpdateWithContent(cardID, setID uuid.UUID, version int64, front, back string) syncdomain.Mutation {
	return syncdomain.Mutation{
		ID: uuid.New(), Type: syncdomain.MutationTypeCardUpdate, CardID: cardID, SetID: setID, Version: version,
		Payload: syncapp.CardPayload{
			SetID: setID, Position: 1,
			Sides: []syncapp.SidePayload{
				{ID: uuid.New(), Position: 1, Content: front},
				{ID: uuid.New(), Position: 2, Content: back},
			},
		},
	}
}

func mustStatus(t *testing.T, results []syncapp.MutationResult, idx int, want syncapp.MutationStatus) {
	t.Helper()
	if results[idx].Status != want {
		t.Fatalf("result[%d]: expected status %q, got %q", idx, want, results[idx].Status)
	}
}

// ---- tests ----

func TestPush_SetCreate_Upserted(t *testing.T) {
	uc, sets, _, _, _, _, _ := newPush()
	learner := uuid.New()
	setID := uuid.New()
	results, err := uc.Execute(context.Background(), learner, []syncdomain.Mutation{
		setMutation(syncdomain.MutationTypeSetCreate, setID, "My Set", 1),
	})
	if err != nil { t.Fatal(err) }
	mustStatus(t, results, 0, syncapp.StatusApplied)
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
	results, err := uc.Execute(ctx, learner, []syncdomain.Mutation{
		setMutation(syncdomain.MutationTypeSetUpdate, setID, "New", 2),
	})
	if err != nil { t.Fatal(err) }
	mustStatus(t, results, 0, syncapp.StatusApplied)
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
	results, err := uc.Execute(ctx, learner, []syncdomain.Mutation{m})
	if err != nil { t.Fatal(err) }
	mustStatus(t, results, 0, syncapp.StatusApplied)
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
	results, err := uc.Execute(ctx, learner, []syncdomain.Mutation{
		cardMutation(syncdomain.MutationTypeCardCreate, cardID, setID, 1),
	})
	if err != nil { t.Fatal(err) }
	mustStatus(t, results, 0, syncapp.StatusApplied)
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
	older := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	cards.Upsert(ctx, libdomain.Card{ID: cardID, SetID: setID, LearnerID: learner, Version: 1, ServerReceivedAt: older})
	results, err := uc.Execute(ctx, learner, []syncdomain.Mutation{
		cardMutation(syncdomain.MutationTypeCardUpdate, cardID, setID, 2),
	})
	if err != nil { t.Fatal(err) }
	mustStatus(t, results, 0, syncapp.StatusApplied)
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
	future := time.Now().UTC().Add(time.Hour)
	now := time.Now().UTC()
	cards.cards[cardID] = libdomain.Card{
		ID: cardID, SetID: setID, LearnerID: learner,
		Version: 5, ServerReceivedAt: future, DeletedAt: &now,
	}
	m := cardMutation(syncdomain.MutationTypeCardUpdate, cardID, setID, 1)
	results, err := uc.Execute(ctx, learner, []syncdomain.Mutation{m})
	if err != nil { t.Fatal(err) }
	mustStatus(t, results, 0, syncapp.StatusSkippedTombstoneWins)
}

// TestPush_CardUpdate_TwoDeviceConflict_PopulatedSnapshot exercises the real
// AC-07 scenario: two devices edit the same Card offline (both branch from base
// version 1) then push in separate batches. The later-received push wins; the
// losing (first-applied) whole-Card version must be preserved as a conflict copy
// whose snapshot actually contains the losing sides — not an empty shell.
func TestPush_CardUpdate_TwoDeviceConflict_PopulatedSnapshot(t *testing.T) {
	uc, sets, cards, sides, _, _, cc := newPush()
	// Deterministic, strictly-increasing server clock across the two batches.
	tA := time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC)
	tB := tA.Add(5 * time.Second)
	clock := []time.Time{tA, tB}
	idx := 0
	uc.Now = func() time.Time { tt := clock[idx]; idx++; return tt }

	learner := uuid.New()
	setID, cardID := uuid.New(), uuid.New()
	ctx := context.Background()
	sets.Upsert(ctx, libdomain.Set{ID: setID, LearnerID: learner, Name: "S", Version: 1})
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	cards.Upsert(ctx, libdomain.Card{ID: cardID, SetID: setID, LearnerID: learner, Position: 1, Version: 1, ServerReceivedAt: base})
	sides.UpsertBatch(ctx, []libdomain.Side{
		{ID: uuid.New(), CardID: cardID, Position: 1, Content: "original-front"},
		{ID: uuid.New(), CardID: cardID, Position: 2, Content: "original-back"},
	})

	// Device A: offline edit, version 2 from base 1 — applied (no conflict yet).
	rA, err := uc.Execute(ctx, learner, []syncdomain.Mutation{
		cardUpdateWithContent(cardID, setID, 2, "deviceA-front", "deviceA-back"),
	})
	if err != nil { t.Fatal(err) }
	mustStatus(t, rA, 0, syncapp.StatusApplied)

	// Device B: concurrent offline edit, also version 2 from base 1, arrives later → wins + conflict copy.
	rB, err := uc.Execute(ctx, learner, []syncdomain.Mutation{
		cardUpdateWithContent(cardID, setID, 2, "deviceB-front", "deviceB-back"),
	})
	if err != nil { t.Fatal(err) }
	mustStatus(t, rB, 0, syncapp.StatusApplied)
	if rB[0].ConflictCopyID == nil {
		t.Fatal("expected a conflict copy for the second concurrent device edit (AC-07)")
	}

	cc.mu.Lock(); defer cc.mu.Unlock()
	if len(cc.copies) != 1 {
		t.Fatalf("expected exactly 1 conflict copy, got %d", len(cc.copies))
	}
	snap := cc.copies[0].Snapshot
	if len(snap.Sides) == 0 {
		t.Fatal("conflict copy snapshot has no sides — the losing version was lost (data loss)")
	}
	// The snapshot must hold device A's losing content, the side data to recover.
	var front string
	for _, s := range snap.Sides {
		if s.Position == 1 { front = s.Content }
	}
	if front != "deviceA-front" {
		t.Fatalf("conflict snapshot should preserve the losing (device A) side content, got front=%q", front)
	}
}

func TestPush_CrossAccount_SetCreateRejected(t *testing.T) {
	uc, sets, _, _, _, _, _ := newPush()
	learnerA, learnerB := uuid.New(), uuid.New()
	setID := uuid.New()
	ctx := context.Background()
	// Learner A owns the Set; B forges a set.create with A's id (client-gen UUID).
	sets.Upsert(ctx, libdomain.Set{ID: setID, LearnerID: learnerA, Name: "A's set", Version: 1})
	results, err := uc.Execute(ctx, learnerB, []syncdomain.Mutation{
		setMutation(syncdomain.MutationTypeSetCreate, setID, "hijacked", 2),
	})
	if err != nil { t.Fatal(err) }
	mustStatus(t, results, 0, syncapp.StatusRejectedNotOwned)
	// A's Set must be untouched.
	s, _ := sets.FindByID(ctx, setID, learnerA)
	if s.Name != "A's set" {
		t.Fatalf("learner B overwrote learner A's Set: name=%q (AC-14 isolation breach)", s.Name)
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
	results, err := uc.Execute(ctx, learner, []syncdomain.Mutation{m})
	if err != nil { t.Fatal(err) }
	mustStatus(t, results, 0, syncapp.StatusApplied)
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
	results, err := uc.Execute(ctx, learner, []syncdomain.Mutation{m})
	if err != nil { t.Fatal(err) }
	mustStatus(t, results, 0, syncapp.StatusApplied)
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
	uc.Execute(ctx, learner, []syncdomain.Mutation{m})
	m.Payload = syncapp.SetPayload{Name: "Changed"}
	results, err := uc.Execute(ctx, learner, []syncdomain.Mutation{m})
	if err != nil { t.Fatal(err) }
	mustStatus(t, results, 0, syncapp.StatusSkippedDuplicate)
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
	results, err := uc.Execute(ctx, learnerB, []syncdomain.Mutation{
		setMutation(syncdomain.MutationTypeSetUpdate, setID, "stolen", 2),
	})
	if err != nil { t.Fatal(err) }
	mustStatus(t, results, 0, syncapp.StatusRejectedNotOwned)
}

func TestPush_CrossAccount_CardUpdateRejected(t *testing.T) {
	uc, sets, cards, _, _, _, _ := newPush()
	learnerA, learnerB := uuid.New(), uuid.New()
	setID, cardID := uuid.New(), uuid.New()
	ctx := context.Background()
	sets.Upsert(ctx, libdomain.Set{ID: setID, LearnerID: learnerA, Name: "S", Version: 1})
	cards.Upsert(ctx, libdomain.Card{ID: cardID, SetID: setID, LearnerID: learnerA, Version: 1})
	results, err := uc.Execute(ctx, learnerB, []syncdomain.Mutation{
		cardMutation(syncdomain.MutationTypeCardUpdate, cardID, setID, 2),
	})
	if err != nil { t.Fatal(err) }
	mustStatus(t, results, 0, syncapp.StatusRejectedNotOwned)
}
