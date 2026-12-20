package value

// MaxMoney adalah batas atas nominal agar perkalian pembanding (mis. pace)
// tetap aman di dalam int64.
const MaxMoney Money = 999_999_999_999_999

// Money merepresentasikan nominal IDR utuh (tanpa pecahan) sebagai int64.
type Money int64

func (m Money) Int64() int64 {
	return int64(m)
}

func (m Money) IsZero() bool {
	return m == 0
}

func (m Money) IsPositive() bool {
	return m > 0
}

func (m Money) IsNegative() bool {
	return m < 0
}

func (m Money) IsNonNegative() bool {
	return m >= 0
}

func (m Money) Add(other Money) Money {
	return m + other
}

func (m Money) Sub(other Money) Money {
	return m - other
}

func (m Money) Abs() Money {
	if m < 0 {
		return -m
	}
	return m
}
