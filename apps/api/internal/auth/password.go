package auth

import (
	"errors"
	"strings"
	"unicode/utf8"
)

const (
	MinPasswordRunes = 10
	// MaxPasswordBytes is bcrypt's input limit; longer passwords would be truncated silently.
	MaxPasswordBytes = 72
)

var (
	ErrPasswordTooShort = errors.New("password must have at least 10 characters")
	ErrPasswordTooLong  = errors.New("password must not exceed 72 bytes")
	ErrPasswordCommon   = errors.New("password is too common")
)

// commonPasswords holds frequent passwords of at least MinPasswordRunes
// characters, German and international, in lower case.
var commonPasswords = map[string]bool{}

func init() {
	for _, p := range strings.Fields(`
		1234567890 0123456789 12345678910 1234567891 0987654321 1q2w3e4r5t 1qaz2wsx3edc
		qwertzuiop qwertyuiop asdfghjkl1 qwertz1234 qwerty1234 qwerty12345 asdf123456
		password12 password123 password1234 passwort12 passwort123 passwort1234
		passwort!! passwort01 hallo12345 hallo123456 hallohallo schatz1234 sommer2024
		sommer2025 sommer2026 winter2024 winter2025 winter2026 fruehling2026 herbst2026
		willkommen willkommen1 willkommen123 geheim1234 geheim12345 iloveyou12 ichliebedich
		fussball12 fussball123 borussia09 schalke04! bayern1900 deutschland deutschland1
		matthias12 matthias123 nahbar1234 nahbar12345 pflege1234 betreuung1 betreuung123
		changeme12 changeme123 letmein123 welcome123 admin12345 administrator
		abcdefghij abc1234567 123123123123
		qwertzuiopü superman123 starwars123 sunshine12 football12 baseball12 princess12
		trustno1234 monkey12345 dragon12345 master12345 michael123 jennifer12
	`) {
		commonPasswords[p] = true
	}
}

// ValidatePassword enforces the password policy for new passwords.
func ValidatePassword(password string) error {
	if len(password) > MaxPasswordBytes {
		return ErrPasswordTooLong
	}
	if utf8.RuneCountInString(password) < MinPasswordRunes {
		return ErrPasswordTooShort
	}
	normalized := strings.ToLower(strings.TrimSpace(password))
	if commonPasswords[normalized] || oneRepeatedRune(normalized) {
		return ErrPasswordCommon
	}
	return nil
}

func oneRepeatedRune(s string) bool {
	first, _ := utf8.DecodeRuneInString(s)
	return strings.Trim(s, string(first)) == ""
}
