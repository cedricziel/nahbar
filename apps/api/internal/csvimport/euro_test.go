package csvimport

import "testing"

func TestEuro(t *testing.T) {
	for value, want := range map[string]int{
		"15,00":      1500,
		"15":         1500,
		"15,6":       1560,
		"15,60 €":    1560,
		"€ 15,60":    1560,
		"15,60 EUR":  1560,
		"1.690,00":   169000,
		"1.690":      169000,
		"1.690,00 €": 169000,
		"1690,5":     169050,
		"556,00 €":   55600,
		" 0,01 ":     1,
	} {
		if got, err := Euro(value); err != nil || got != want {
			t.Errorf("Euro(%q) = %d, %v, want %d", value, got, err, want)
		}
	}
	for _, value := range []string{"", "fünfzehn", "0", "0,00", "-15,00", "15.60", "15,605", "1,2,3", "1.69", "15 Euro pro Stunde", "1.690.5"} {
		if got, err := Euro(value); err == nil {
			t.Errorf("Euro(%q) = %d, accepted", value, got)
		}
	}
}
