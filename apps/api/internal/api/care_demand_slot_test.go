package api

import "testing"

// Story: betreuungsbedarf: Serie ohne Zuordnung im Zeitfenster
// Story: betreuungsbedarf: Serie passt zu keinem Einsatz
// Story: betreuungsbedarf: Zuordnung schlägt die Uhrzeit
func TestSlotOfSeries(t *testing.T) {
	morning := slotWindow{id: "morning", from: "08:00"}
	evening := slotWindow{id: "evening", from: "17:30", to: "19:00"}
	late := slotWindow{id: "late", from: "18:30", to: "20:00"}
	noTime := slotWindow{id: "none"}

	for name, c := range map[string]struct {
		series plannedSeries
		slots  []slotWindow
		want   int
	}{
		"the slot the series carries wins over its start":   {plannedSeries{slotID: "evening", start: "08:00"}, []slotWindow{morning, evening}, 1},
		"a carried slot that is gone counts for none":       {plannedSeries{slotID: "gone", start: "08:00"}, []slotWindow{morning, evening}, -1},
		"the only slot owns every series":                   {plannedSeries{start: "13:00"}, []slotWindow{morning}, 0},
		"a start time matches the slot starting then":       {plannedSeries{start: "08:00"}, []slotWindow{morning, evening}, 0},
		"another start does not match a start time":         {plannedSeries{start: "08:30"}, []slotWindow{morning, evening}, -1},
		"a start inside a window matches":                   {plannedSeries{start: "18:00"}, []slotWindow{morning, evening}, 1},
		"the window start is inside":                        {plannedSeries{start: "17:30"}, []slotWindow{morning, evening}, 1},
		"the window end is inside":                          {plannedSeries{start: "19:00"}, []slotWindow{morning, evening}, 1},
		"a minute before the window is outside":             {plannedSeries{start: "17:29"}, []slotWindow{morning, evening}, -1},
		"a minute after the window is outside":              {plannedSeries{start: "19:01"}, []slotWindow{morning, evening}, -1},
		"two windows that both contain the start are none":  {plannedSeries{start: "18:45"}, []slotWindow{evening, late}, -1},
		"a slot without a time takes no series by its time": {plannedSeries{start: "08:00"}, []slotWindow{noTime, morning}, 1},
		"slots without a time take none of several":         {plannedSeries{start: "08:00"}, []slotWindow{noTime, {id: "other"}}, -1},
		"no slot, no match":                                 {plannedSeries{start: "08:00"}, nil, -1},
	} {
		if got := slotOfSeries(c.series, c.slots); got != c.want {
			t.Errorf("%s: slotOfSeries = %d, want %d", name, got, c.want)
		}
	}
}
