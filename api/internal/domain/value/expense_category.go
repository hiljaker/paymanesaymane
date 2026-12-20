package value

type ExpenseCategory string

const (
	CategoryFood          ExpenseCategory = "Food"
	CategoryTransport     ExpenseCategory = "Transport"
	CategoryShopping      ExpenseCategory = "Shopping"
	CategoryEntertainment ExpenseCategory = "Entertainment"
	CategoryBills         ExpenseCategory = "Bills"
	CategoryHealth        ExpenseCategory = "Health"
	CategoryEducation     ExpenseCategory = "Education"
	CategoryOther         ExpenseCategory = "Other"
)

func (c ExpenseCategory) IsValid() bool {
	switch c {
	case CategoryFood,
		CategoryTransport,
		CategoryShopping,
		CategoryEntertainment,
		CategoryBills,
		CategoryHealth,
		CategoryEducation,
		CategoryOther:
		return true
	default:
		return false
	}
}
