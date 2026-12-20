package value

import "testing"

func TestExpenseCategoryIsValid(t *testing.T) {
	t.Parallel()

	valid := []ExpenseCategory{
		CategoryFood,
		CategoryTransport,
		CategoryShopping,
		CategoryEntertainment,
		CategoryBills,
		CategoryHealth,
		CategoryEducation,
		CategoryOther,
	}
	for _, category := range valid {
		t.Run(string(category), func(t *testing.T) {
			t.Parallel()
			if !category.IsValid() {
				t.Fatalf("IsValid() = false for %q", category)
			}
		})
	}

	invalid := []ExpenseCategory{"", "food", "Groceries", "Other "}
	for _, category := range invalid {
		t.Run("invalid "+string(category), func(t *testing.T) {
			t.Parallel()
			if category.IsValid() {
				t.Fatalf("IsValid() = true for %q", category)
			}
		})
	}
}
