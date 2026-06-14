package domain_test

import (
	"testing"

	"github.com/flashcards-app/backend/library/domain"
	"github.com/google/uuid"
)

func TestNewSet_RejectsBlankName(t *testing.T) {
	for _, name := range []string{"", "   ", "\t"} {
		_, err := domain.NewSet(uuid.New(), uuid.New(), name)
		if err != domain.ErrSetNameBlank {
			t.Fatalf("name %q: expected ErrSetNameBlank, got %v", name, err)
		}
	}
}

func TestNewSet_AcceptsNonBlankName(t *testing.T) {
	id := uuid.New()
	learnerID := uuid.New()
	s, err := domain.NewSet(id, learnerID, "Spanish Vocab")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if s.Name != "Spanish Vocab" || s.ID != id || s.LearnerID != learnerID {
		t.Fatal("set fields not stored correctly")
	}
}
