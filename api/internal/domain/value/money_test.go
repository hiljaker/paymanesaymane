package value

import (
	"testing"
)

func TestMoneyArithmetic(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		money     Money
		wantZero  bool
		wantPos   bool
		wantNeg   bool
		wantNonNg bool
		wantAbs   Money
	}{
		{name: "zero", money: 0, wantZero: true, wantNonNg: true, wantAbs: 0},
		{name: "positive", money: 1500, wantPos: true, wantNonNg: true, wantAbs: 1500},
		{name: "negative", money: -2500, wantNeg: true, wantAbs: 2500},
		{name: "max money is positive", money: MaxMoney, wantPos: true, wantNonNg: true, wantAbs: MaxMoney},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := tt.money.IsZero(); got != tt.wantZero {
				t.Fatalf("IsZero() = %v, want %v", got, tt.wantZero)
			}
			if got := tt.money.IsPositive(); got != tt.wantPos {
				t.Fatalf("IsPositive() = %v, want %v", got, tt.wantPos)
			}
			if got := tt.money.IsNegative(); got != tt.wantNeg {
				t.Fatalf("IsNegative() = %v, want %v", got, tt.wantNeg)
			}
			if got := tt.money.IsNonNegative(); got != tt.wantNonNg {
				t.Fatalf("IsNonNegative() = %v, want %v", got, tt.wantNonNg)
			}
			if got := tt.money.Abs(); got != tt.wantAbs {
				t.Fatalf("Abs() = %d, want %d", got, tt.wantAbs)
			}
		})
	}
}

func TestMoneyAddSubInt64(t *testing.T) {
	t.Parallel()

	money := Money(10_000)
	if got := money.Add(2_500); got != 12_500 {
		t.Fatalf("Add() = %d, want 12500", got)
	}
	if got := money.Sub(15_000); got != -5_000 {
		t.Fatalf("Sub() = %d, want -5000", got)
	}
	if got := money.Int64(); got != 10_000 {
		t.Fatalf("Int64() = %d, want 10000", got)
	}
}
