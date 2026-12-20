package expense

import (
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/hiljaker/paymanesaymane/api/internal/domain"
	"github.com/hiljaker/paymanesaymane/api/internal/domain/value"
)

const MaxNoteLength = 200

type NewInput struct {
	ID         uuid.UUID
	BudgetID   uuid.UUID
	Amount     value.Money
	OccurredOn value.LocalDate
	Category   value.ExpenseCategory
	Note       string
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

type Expense struct {
	id         uuid.UUID
	budgetID   uuid.UUID
	amount     value.Money
	occurredOn value.LocalDate
	category   value.ExpenseCategory
	note       string
	createdAt  time.Time
	updatedAt  time.Time
}

func New(input NewInput) (Expense, error) {
	if input.ID == uuid.Nil || input.BudgetID == uuid.Nil {
		return Expense{}, fmt.Errorf("expense ID/budget ID kosong: %w", domain.ErrInvalidID)
	}
	if input.Amount <= 0 || input.Amount > value.MaxMoney {
		return Expense{}, fmt.Errorf("jumlah pengeluaran %d: %w", input.Amount, domain.ErrInvalidExpenseAmount)
	}
	if input.OccurredOn.IsZero() {
		return Expense{}, fmt.Errorf("tanggal pengeluaran kosong: %w", domain.ErrInvalidLocalDate)
	}
	if !input.Category.IsValid() {
		return Expense{}, fmt.Errorf("kategori %q: %w", input.Category, domain.ErrInvalidExpenseCategory)
	}
	note := strings.TrimSpace(input.Note)
	if utf8.RuneCountInString(note) > MaxNoteLength {
		return Expense{}, fmt.Errorf("panjang catatan %d: %w", utf8.RuneCountInString(note), domain.ErrExpenseNoteTooLong)
	}

	updatedAt := input.UpdatedAt
	if updatedAt.IsZero() {
		updatedAt = input.CreatedAt
	}
	return Expense{
		id:         input.ID,
		budgetID:   input.BudgetID,
		amount:     input.Amount,
		occurredOn: input.OccurredOn,
		category:   input.Category,
		note:       note,
		createdAt:  input.CreatedAt,
		updatedAt:  updatedAt,
	}, nil
}

func (e Expense) ID() uuid.UUID {
	return e.id
}

func (e Expense) BudgetID() uuid.UUID {
	return e.budgetID
}

func (e Expense) Amount() value.Money {
	return e.amount
}

func (e Expense) OccurredOn() value.LocalDate {
	return e.occurredOn
}

func (e Expense) Category() value.ExpenseCategory {
	return e.category
}

func (e Expense) Note() string {
	return e.note
}

func (e Expense) CreatedAt() time.Time {
	return e.createdAt
}

func (e Expense) UpdatedAt() time.Time {
	return e.updatedAt
}
