package testtarget

import "testing"

func TestLocalAcceptsOnlyLoopbackTargets(t *testing.T) {
	for raw, want := range map[string]string{
		"http://127.0.0.1:18080/":  "http://127.0.0.1:18080",
		"http://localhost:8080":    "http://localhost:8080",
		"http://[::1]:8080":        "http://[::1]:8080",
		"https://nahbar.58lab.org": "",
		"http://10.0.0.5:8080":     "",
		"http://localhost.evil.io": "",
		"":                         "",
		"not a url":                "",
	} {
		got, err := Local(raw)
		if want == "" {
			if err == nil {
				t.Errorf("Local(%q) = %q, want an error", raw, got)
			}
			continue
		}
		if err != nil || got != want {
			t.Errorf("Local(%q) = %q, %v; want %q", raw, got, err, want)
		}
	}
}
