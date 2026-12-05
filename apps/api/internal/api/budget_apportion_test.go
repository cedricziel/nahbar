package api

import (
	"slices"
	"testing"
)

func TestApportionKeepsTheTotal(t *testing.T) {
	for _, tc := range []struct {
		total   int
		weights []float64
		want    []int
	}{
		{1502, []float64{1501.5}, []int{1502}},
		{100, []float64{1, 1, 1}, []int{34, 33, 33}},
		{1000, []float64{750, 250}, []int{750, 250}},
		{50, []float64{0, 0}, []int{50, 0}},
		{-300, []float64{2, 1}, []int{-200, -100}},
	} {
		if got := apportion(tc.total, tc.weights); !slices.Equal(got, tc.want) {
			t.Errorf("apportion(%d, %v) = %v, want %v", tc.total, tc.weights, got, tc.want)
		}
	}
}
