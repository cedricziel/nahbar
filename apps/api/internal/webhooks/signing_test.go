package webhooks

import (
	"encoding/base64"
	"strings"
	"testing"
)

// The vector is the worked example of the Standard Webhooks specification.
func TestSignMatchesStandardWebhooksVector(t *testing.T) {
	const (
		secret = "whsec_MfKQ9r8GKYqrTwjUPD8ILPZIo2LaLaSw"
		id     = "msg_p5jXN8AQM9LWM0D4loKWxJek"
		body   = `{"test": 2432232314}`
		want   = "v1,g0hM9SsE+OTPJTGt/tmIKtSyZlE3uFJELVlNIOLJ1OE="
	)
	got, err := Sign(secret, id, 1614265330, []byte(body))
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatalf("signature %q, want %q", got, want)
	}
}

func TestSignRejectsMalformedSecret(t *testing.T) {
	for _, secret := range []string{"", "whsec_", "whsec_%%%", "plain"} {
		if _, err := Sign(secret, "id", 1, nil); err == nil {
			t.Errorf("secret %q accepted", secret)
		}
	}
}

func TestNewSecretIsWhsecWith32RandomBytes(t *testing.T) {
	a, b := NewSecret(), NewSecret()
	if a == b {
		t.Fatal("two secrets are equal")
	}
	raw, ok := strings.CutPrefix(a, "whsec_")
	if !ok {
		t.Fatalf("secret %q lacks the whsec_ prefix", a)
	}
	key, err := base64.StdEncoding.DecodeString(raw)
	if err != nil || len(key) != 32 {
		t.Fatalf("secret key is %d bytes (%v), want 32", len(key), err)
	}
	if _, err := Sign(a, "id", 1, nil); err != nil {
		t.Fatalf("own secret does not sign: %v", err)
	}
}
