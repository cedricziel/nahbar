package auth

import (
	"crypto/hmac"
	"crypto/sha256"
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type Claims struct {
	UserID     string `json:"uid"`
	TenantID   string `json:"tid"`
	TenantName string `json:"tenantName"`
	Name       string `json:"name"`
	Email      string `json:"email"`
	Team       string `json:"team"`
	EmployeeID string `json:"employeeId,omitempty"`
	ClientID   string `json:"clientId,omitempty"`
	// APIKeyID is set only for requests authenticated with an nk_ key; never serialized into a JWT.
	APIKeyID string `json:"-"`
	// OAuthGrantID is set only for requests authenticated with an OAuth access token; never serialized into a JWT.
	OAuthGrantID string `json:"-"`
	// TokenVersion must match users.token_version; bumping the column revokes the token.
	TokenVersion int `json:"tv"`
	// DeviceID names the approved device the session is bound to, if the
	// tenant requires device approval; removing the device ends the session.
	DeviceID string `json:"did,omitempty"`
	jwt.RegisteredClaims
}

func HashPassword(password string) (string, error) {
	b, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(b), err
}

func CheckPassword(hash, password string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}

// Issuer marks tokens from NewToken; claims built from an API key carry none.
const Issuer = "matthias"

// Audience names the token format: tokens without a role, whose rights the
// API reads from the database on every request.
const Audience = "nahbar-api-v2"

// signingKey derives the token key from JWT_SECRET. Versions that put the role
// into the token signed with the secret itself, so neither side can verify the
// other's tokens: a rolled-back image cannot misread a token without a role.
func signingKey(secret string) []byte {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte("nahbar-jwt-v2"))
	return mac.Sum(nil)
}

func NewToken(secret string, claims Claims, ttl time.Duration) (string, error) {
	now := time.Now()
	claims.RegisteredClaims = jwt.RegisteredClaims{
		Subject:   claims.UserID,
		Issuer:    Issuer,
		Audience:  jwt.ClaimStrings{Audience},
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(signingKey(secret))
}

func ParseToken(secret, token string) (*Claims, error) {
	parsed, err := jwt.ParseWithClaims(token, &Claims{}, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return signingKey(secret), nil
	}, jwt.WithAudience(Audience))
	if err != nil {
		return nil, err
	}
	claims, ok := parsed.Claims.(*Claims)
	if !ok || !parsed.Valid {
		return nil, errors.New("invalid token")
	}
	return claims, nil
}
