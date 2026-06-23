package domain_test

import (
	"testing"

	"github.com/flashcards-app/backend/library/domain"
	"github.com/google/uuid"
)

func TestValidateSides_AllBlankReturnsErrAllSidesBlank(t *testing.T) {
	sides := []domain.Side{
		{ID: uuid.New(), CardID: uuid.New(), Position: 1, Content: ""},
		{ID: uuid.New(), CardID: uuid.New(), Position: 2, Content: "   "},
	}
	if err := domain.ValidateSides(sides); err != domain.ErrAllSidesBlank {
		t.Fatalf("expected ErrAllSidesBlank, got %v", err)
	}
}

func TestValidateSides_SingleNonBlankSideIsValid(t *testing.T) {
	sides := []domain.Side{
		{ID: uuid.New(), CardID: uuid.New(), Position: 1, Content: "front text"},
	}
	if err := domain.ValidateSides(sides); err != nil {
		t.Fatalf("single-sided card should be valid, got %v", err)
	}
}

func TestValidateSides_AtLeastOneNonBlankIsValid(t *testing.T) {
	sides := []domain.Side{
		{ID: uuid.New(), CardID: uuid.New(), Position: 1, Content: ""},
		{ID: uuid.New(), CardID: uuid.New(), Position: 2, Content: "back text"},
	}
	if err := domain.ValidateSides(sides); err != nil {
		t.Fatalf("card with one non-blank side should be valid, got %v", err)
	}
}

func TestCard_IsDeleted(t *testing.T) {
	c := domain.Card{}
	if c.IsDeleted() {
		t.Fatal("card with nil DeletedAt should not be deleted")
	}
	now := domain.NowUTC()
	c.DeletedAt = &now
	if !c.IsDeleted() {
		t.Fatal("card with non-nil DeletedAt should be deleted")
	}
}
