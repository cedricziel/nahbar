package api

import "testing"

func TestServiceTypeIndexResolve(t *testing.T) {
	index := newServiceTypeIndex([]importServiceType{
		{id: "1", name: "Alltagsbegleitung", code: "AB"},
		{id: "2", name: "Hauswirtschaft", code: "HW"},
		{id: "3", name: "Einzelbetreuung", code: "EB"},
	})
	cases := []struct {
		value, id, reason string
	}{
		{"Alltagsbegleitung", "1", ""},
		{"hauswirtschaft", "2", ""},
		{"  HAUSWIRTSCHAFT ", "2", ""},
		{"EB", "3", ""},
		{"eb", "3", ""},
		{"", "", ""},
		{"   ", "", ""},
		{"Gartenpflege", "", "Leistungsart „Gartenpflege“ nicht gefunden"},
	}
	for _, c := range cases {
		id, _, reason := index.resolve(c.value)
		if id != c.id || reason != c.reason {
			t.Errorf("resolve(%q) = %q, %q; want %q, %q", c.value, id, reason, c.id, c.reason)
		}
	}
}

func TestServiceTypeIndexPrefersNameOverForeignCode(t *testing.T) {
	index := newServiceTypeIndex([]importServiceType{
		{id: "1", name: "Hilfe", code: "X"},
		{id: "2", name: "X", code: "Y"},
	})
	if id, _, _ := index.resolve("x"); id != "2" {
		t.Errorf("resolve(x) = %q, want the service type named X", id)
	}
}
