package webhooks

import "testing"

func TestWithoutLocationDropsLocationKeysOnly(t *testing.T) {
	got, err := withoutLocation([]byte(`{"id":"1","start_lat":51.2,"end_lng":6.7,"accuracy":3,"latest":true,"flat":1,"city":"Neuss"}`))
	if err != nil {
		t.Fatal(err)
	}
	if want := `{"city":"Neuss","flat":1,"id":"1","latest":true}`; string(got) != want {
		t.Errorf("got %s, want %s", got, want)
	}
	for _, in := range [][]byte{nil, []byte(`null`)} {
		if got, err := withoutLocation(in); err != nil || string(got) != "null" {
			t.Errorf("withoutLocation(%q) = %s, %v, want null", in, got, err)
		}
	}
}
