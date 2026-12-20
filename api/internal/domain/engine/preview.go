package engine

import (
	"math/big"

	"github.com/hiljaker/paymanesaymane/api/internal/domain/value"
)

// Pace adalah indikator laju pengeluaran relatif terhadap pool yang bisa dialokasikan.
type Pace string

const (
	PaceOnTrack Pace = "ON_TRACK"
	PaceAtRisk  Pace = "AT_RISK"
	PaceOver    Pace = "OVER"
)

// PreviewResult adalah hasil simulasi "Boleh Belanja?" tanpa side effect.
type PreviewResult struct {
	ReferenceDate value.LocalDate
	Before        StateSnapshot
	After         StateSnapshot
	NextActiveDay *NextActiveDayImpact
	Pace          Pace
}

// NewPreview merangkai before/after state hasil simulasi menjadi PreviewResult.
func NewPreview(
	before, after *BudgetState,
	referenceDate value.LocalDate,
	hypothetical value.Money,
) *PreviewResult {
	if before == nil || after == nil || hypothetical <= 0 {
		return nil
	}
	impact := NewExpenseImpact(before, after, referenceDate)
	if impact == nil {
		return nil
	}
	return &PreviewResult{
		ReferenceDate: referenceDate,
		Before:        impact.Before,
		After:         impact.After,
		NextActiveDay: impact.NextActiveDay,
		Pace:          ClassifyPace(before, hypothetical),
	}
}

// ClassifyPace menentukan pace dari state sebelum pengeluaran hipotetis dan nominalnya.
func ClassifyPace(before *BudgetState, hypothetical value.Money) Pace {
	if before == nil {
		return PaceAtRisk
	}
	pool := before.AllocatablePool
	spentAfter := before.TotalSpent.Add(hypothetical)
	if spentAfter > pool {
		return PaceOver
	}
	totalEligible := 0
	elapsedEligible := 0
	for _, day := range before.Timeline {
		if !day.IsEligible {
			continue
		}
		totalEligible++
		if !day.Date.After(before.ReferenceDate) {
			elapsedEligible++
		}
	}
	if totalEligible == 0 {
		return PaceOnTrack
	}
	if elapsedEligible == 0 {
		if spentAfter.IsZero() {
			return PaceOnTrack
		}
		return PaceAtRisk
	}
	if spentAfter.IsZero() {
		return PaceOnTrack
	}
	left := new(big.Int).Mul(big.NewInt(spentAfter.Int64()), big.NewInt(int64(totalEligible)))
	right := new(big.Int).Mul(big.NewInt(pool.Int64()), big.NewInt(int64(elapsedEligible)))
	if left.Cmp(right) <= 0 {
		return PaceOnTrack
	}
	return PaceAtRisk
}
