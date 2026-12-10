package api

import (
	"slices"
	"testing"
)

func testCell(employee string, group int, warnings int, detour *int, remaining float64, known int) boardCell {
	c := boardCell{group: group, known: known, name: employee, BoardSuggestion: BoardSuggestion{
		EmployeeID: employee, Week: "a", Weekday: 1, Fits: true, DetourMinutes: detour, RemainingHours: remaining,
		Warnings: make([]string, warnings)}}
	return c
}

func mins(m int) *int { return &m }

func TestOrderBoardCells(t *testing.T) {
	blocked := testCell("Anna", 0, 0, mins(0), 20, 9)
	blocked.Fits = false
	tests := []struct {
		name  string
		cells []boardCell
		want  []string
	}{
		{"regular carer before preferred before the rest",
			[]boardCell{testCell("C", 2, 0, mins(1), 9, 0), testCell("B", 1, 0, mins(5), 1, 0), testCell("A", 0, 0, mins(30), 0, 0)},
			[]string{"A", "B", "C"}},
		{"no warning before a warning inside a group",
			[]boardCell{testCell("A", 2, 1, mins(1), 9, 0), testCell("B", 2, 0, mins(30), 1, 0)},
			[]string{"B", "A"}},
		{"less detour first",
			[]boardCell{testCell("A", 2, 0, mins(12), 9, 0), testCell("B", 2, 0, mins(8), 1, 0)},
			[]string{"B", "A"}},
		{"an unknown way after a known one",
			[]boardCell{testCell("A", 2, 0, nil, 9, 0), testCell("B", 2, 0, mins(40), 1, 0)},
			[]string{"B", "A"}},
		{"unknown ways by hours to the Soll",
			[]boardCell{testCell("A", 2, 0, nil, 3, 0), testCell("B", 2, 0, nil, 8, 0)},
			[]string{"B", "A"}},
		{"more hours to the Soll first",
			[]boardCell{testCell("A", 2, 0, mins(8), 3, 9), testCell("B", 2, 0, mins(8), 5, 0)},
			[]string{"B", "A"}},
		{"more earlier visits first, then the name",
			[]boardCell{testCell("A", 2, 0, mins(8), 3, 0), testCell("B", 2, 0, mins(8), 3, 4), testCell("C", 2, 0, mins(8), 3, 4)},
			[]string{"B", "C", "A"}},
		{"cells that do not fit come last and have no rank",
			[]boardCell{blocked, testCell("B", 2, 1, nil, 0, 0)},
			[]string{"B", "Anna"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			orderBoardCells(tt.cells)
			var got []string
			for i, c := range tt.cells {
				got = append(got, c.name)
				if want := i + 1; c.Fits && c.Rank != want || !c.Fits && c.Rank != 0 {
					t.Errorf("rank of %s = %d, want %d", c.name, c.Rank, want)
				}
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("order = %v, want %v", got, tt.want)
			}
		})
	}
}
