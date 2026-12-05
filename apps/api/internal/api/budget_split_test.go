package api

import (
	"testing"
	"time"

	"matthias/api/internal/budget"
)

func TestCoverableSpreadsTheAmountLikeTheUse(t *testing.T) {
	jan := budget.Of(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC))
	before := budget.Input{
		Start:          time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
		CareLevel:      2,
		Entlastung:     budget.Schedule{{ValidFrom: time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC), Cents: 13100}},
		EntlastungUsed: map[budget.YM]int{jan: 8100}, VerhinderungUsed: map[budget.YM]int{},
	}
	for _, tc := range []struct {
		name   string
		shares []usageShare
		total  int
		want   int
	}{
		{"fits", []usageShare{{month: jan + 1, weight: 1}}, 10000, 10000},
		{"one month", []usageShare{{month: jan + 1, weight: 1}}, 30000, 18100},
		// January has 50,00 € left, so half the invoice may be at most that.
		{"two months", []usageShare{{month: jan, weight: 1}, {month: jan + 1, weight: 1}}, 20000, 10000},
		{"nothing left", []usageShare{{month: jan - 1, weight: 1}}, 5000, 0},
	} {
		if got := coverable(before, tc.shares, tc.total); got != tc.want {
			t.Errorf("%s: coverable = %d, want %d", tc.name, got, tc.want)
		}
	}
}
