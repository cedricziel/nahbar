package auth

import (
	"errors"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const secret = "unit-test-secret-0123456789abcdef"

// previousParseToken is the token check of the version before roles moved
// into the database, verbatim: it verifies with the plain secret and reads a
// missing role as an empty one. A rolled-back image runs exactly this.
func previousParseToken(secret, token string) (jwt.MapClaims, error) {
	parsed, err := jwt.ParseWithClaims(token, jwt.MapClaims{}, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return []byte(secret), nil
	})
	if err != nil {
		return nil, err
	}
	return parsed.Claims.(jwt.MapClaims), nil
}

func TestTokenRoundTrip(t *testing.T) {
	tok, err := NewToken(secret, Claims{UserID: "u1", TenantID: "t1", TokenVersion: 3}, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	c, err := ParseToken(secret, tok)
	if err != nil {
		t.Fatal(err)
	}
	if c.UserID != "u1" || c.TenantID != "t1" || c.TokenVersion != 3 || c.Issuer != Issuer {
		t.Fatalf("claims %+v", c)
	}
}

func TestThePreviousVersionCannotVerifyNewTokens(t *testing.T) {
	tok, err := NewToken(secret, Claims{UserID: "u1", TenantID: "t1"}, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := previousParseToken(secret, tok); err == nil {
		t.Fatal("the previous token check accepted a token without a role")
	}
	payload, _, err := jwt.NewParser().ParseUnverified(tok, jwt.MapClaims{})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := payload.Claims.(jwt.MapClaims)["role"]; ok {
		t.Fatal("the token still carries a role")
	}
}

func TestNewVersionRejectsPreviousTokens(t *testing.T) {
	previous := jwt.MapClaims{
		"uid": "u1", "tid": "t1", "role": "office", "tv": 0, "iss": Issuer, "sub": "u1",
		"exp": time.Now().Add(time.Hour).Unix(),
	}
	tok, err := jwt.NewWithClaims(jwt.SigningMethodHS256, previous).SignedString([]byte(secret))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ParseToken(secret, tok); err == nil {
		t.Fatal("a token of the previous version was accepted")
	}
}

func TestTokensNeedTheAudience(t *testing.T) {
	// Signed with the right key but meant for another audience.
	claims := jwt.MapClaims{"uid": "u1", "tid": "t1", "iss": Issuer, "aud": "someone-else", "exp": time.Now().Add(time.Hour).Unix()}
	tok, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(signingKey(secret))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ParseToken(secret, tok); err == nil {
		t.Fatal("a token for another audience was accepted")
	}
}
