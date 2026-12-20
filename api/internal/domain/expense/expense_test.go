package expense

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/hiljaker/paymanesaymane/api/internal/domain"
	"github.com/hiljaker/paymanesaymane/api/internal/domain/value"
)

func validInput(t *testing.T) NewInput {
	t.Helper()
	occurredOn, err := value.ParseLocalDate("2026-12-21")
	if err != nil {
		t.Fatalf("ParseLocalDate: %v", err)
	}
	createdAt := time.Date(2026, time.December, 21, 10, 0, 0, 0, time.UTC)
	return NewInput{
		ID:         uuid.New(),
		BudgetID:   uuid.New(),
		Amount:     value.Money(45_000),
		OccurredOn: occurredOn,
		Category:   value.CategoryFood,
		Note:       "  Makan siang  ",
		CreatedAt:  createdAt,
	}
}

func TestNewExpenseValid(t *testing.T) {
	t.Parallel()

	input := validInput(t)
	got, err := New(input)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if got.Note() != "Makan siang" {
		t.Fatalf("Note() = %q, want trimmed", got.Note())
	}
	if !got.UpdatedAt().Equal(input.CreatedAt) {
		t.Fatalf("UpdatedAt() should default to CreatedAt")
	}
	if got.ID() != input.ID || got.BudgetID() != input.BudgetID {
		t.Fatalf("ID/BudgetID mismatch")
	}
	if got.Amount() != input.Amount || !got.OccurredOn().IsEqual(input.OccurredOn) {
		t.Fatalf("Amount/OccurredOn mismatch")
	}
	if got.Category() != input.Category {
		t.Fatalf("Category() = %q, want %q", got.Category(), input.Category)
	}
}

func TestNewExpenseValidation(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		mutate    func(*NewInput)
		wantError error
	}{
		{
			name:      "nil id",
			mutate:    func(in *NewInput) { in.ID = uuid.Nil },
			wantError: domain.ErrInvalidID,
		},
		{
			name:      "nil budget id",
			mutate:    func(in *NewInput) { in.BudgetID = uuid.Nil },
			wantError: domain.ErrInvalidID,
		},
		{
			name:      "zero amount",
			mutate:    func(in *NewInput) { in.Amount = 0 },
			wantError: domain.ErrInvalidExpenseAmount,
		},
		{
			name:      "negative amount",
			mutate:    func(in *NewInput) { in.Amount = -100 },
			wantError: domain.ErrInvalidExpenseAmount,
		},
		{
			name:      "amount beyond max",
			mutate:    func(in *NewInput) { in.Amount = value.MaxMoney + 1 },
			wantError: domain.ErrInvalidExpenseAmount,
		},
		{
			name:      "zero occurred on",
			mutate:    func(in *NewInput) { in.OccurredOn = value.LocalDate{} },
			wantError: domain.ErrInvalidLocalDate,
		},
		{
			name:      "invalid category",
			mutate:    func(in *NewInput) { in.Category = "Groceries" },
			wantError: domain.ErrInvalidExpenseCategory,
		},
		{
			name:      "note too long",
			mutate:    func(in *NewInput) { in.Note = strings.Repeat("x", MaxNoteLength+1) },
			wantError: domain.ErrExpenseNoteTooLong,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			input := validInput(t)
			tt.mutate(&input)
			_, err := New(input)
			if !errors.Is(err, tt.wantError) {
				t.Fatalf("err = %v, want %v", err, tt.wantError)
			}
		})
	}
}

func TestNewExpenseAcceptsUnicodeNoteAtLimit(t *testing.T) {
	t.Parallel()

	input := validInput(t)
	input.Note = strings.Repeat("😀", MaxNoteLength)
	got, err := New(input)
	if err != nil {
		t.Fatalf("note with exactly %d runes should be accepted: %v", MaxNoteLength, err)
	}
	if len([]rune(got.Note())) != MaxNoteLength {
		t.Fatalf("stored note runes = %d, want %d", len([]rune(got.Note())), MaxNoteLength)
	}
}
