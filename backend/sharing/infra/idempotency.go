package infra

import (
	"context"
	"sync"
	"time"

	sharingapp "github.com/flashcards-app/backend/sharing/app"
	"github.com/google/uuid"
)

type idempotencyEntry struct {
	result    sharingapp.ForkResult
	expiresAt time.Time
}

// InMemForkIdempotencyStore is a simple in-memory cache for fork idempotency keys.
// TTL is 24 hours per ADR-0009. In a horizontally-scaled deployment this should be
// replaced with a distributed cache (Redis), but for v1 a single process is sufficient.
type InMemForkIdempotencyStore struct {
	mu      sync.Mutex
	entries map[uuid.UUID]idempotencyEntry
	ttl     time.Duration
}

func NewInMemForkIdempotencyStore() *InMemForkIdempotencyStore {
	return &InMemForkIdempotencyStore{
		entries: make(map[uuid.UUID]idempotencyEntry),
		ttl:     24 * time.Hour,
	}
}

func (s *InMemForkIdempotencyStore) Load(_ context.Context, key uuid.UUID) (sharingapp.ForkResult, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	e, ok := s.entries[key]
	if !ok || time.Now().After(e.expiresAt) {
		delete(s.entries, key)
		return sharingapp.ForkResult{}, false, nil
	}
	return e.result, true, nil
}

func (s *InMemForkIdempotencyStore) Store(_ context.Context, key uuid.UUID, result sharingapp.ForkResult) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.entries[key] = idempotencyEntry{result: result, expiresAt: time.Now().Add(s.ttl)}
	return nil
}
