package auth

import (
	"errors"
	"strings"
	"testing"
)

func TestValidatePassword(t *testing.T) {
	for _, c := range []struct {
		password string
		want     error
	}{
		{"kurz-1234", ErrPasswordTooShort},
		{"Grüße-1234", nil},
		{"Passwort123", ErrPasswordCommon},
		{"PASSWORT123", ErrPasswordCommon},
		{"  passwort123 ", ErrPasswordCommon},
		{"Wolke-Tasse-Baum", nil},
		{strings.Repeat("ä", 37), ErrPasswordTooLong},
		{strings.Repeat("a", 72), ErrPasswordCommon},
		{strings.Repeat("ab", 36), nil},
	} {
		if got := ValidatePassword(c.password); !errors.Is(got, c.want) {
			t.Errorf("ValidatePassword(%q) = %v, want %v", c.password, got, c.want)
		}
	}
}
