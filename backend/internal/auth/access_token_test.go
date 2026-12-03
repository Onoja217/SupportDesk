package auth

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestAccessTokenIssueAndValidate(t *testing.T) {
	manager, err := NewAccessTokenManager([]byte(strings.Repeat("s", 32)), "issuer", "audience", 15*time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	token, err := manager.Issue("user-123", "customer")
	if err != nil {
		t.Fatal(err)
	}
	claims, err := manager.Validate(token)
	if err != nil {
		t.Fatalf("Validate() error = %v", err)
	}
	if claims.Subject != "user-123" || claims.Role != "customer" || claims.Issuer != "issuer" || claims.Audience != "audience" {
		t.Fatalf("unexpected claims: %#v", claims)
	}
}

func TestAccessTokenRejectsTamperingAndWrongAudience(t *testing.T) {
	key := []byte(strings.Repeat("s", 32))
	manager, _ := NewAccessTokenManager(key, "issuer", "audience", time.Minute)
	token, err := manager.Issue("user-123", "customer")
	if err != nil {
		t.Fatal(err)
	}
	tampered := token[:len(token)-1] + "A"
	if _, err := manager.Validate(tampered); err == nil {
		t.Fatal("tampered token was accepted")
	}
	other, _ := NewAccessTokenManager(key, "issuer", "other-audience", time.Minute)
	if _, err := other.Validate(token); err == nil {
		t.Fatal("token for another audience was accepted")
	}
}

func TestAccessTokenRejectsWeakKeyAndExcessiveTTL(t *testing.T) {
	if _, err := NewAccessTokenManager([]byte("weak"), "issuer", "audience", time.Minute); err == nil {
		t.Fatal("weak key was accepted")
	}
	if _, err := NewAccessTokenManager([]byte(strings.Repeat("s", 32)), "issuer", "audience", 16*time.Minute); err == nil {
		t.Fatal("excessive TTL was accepted")
	}
}

func TestAccessTokenRejectsDuplicateAndUnknownJSONFields(t *testing.T) {
	key := []byte(strings.Repeat("s", 32))
	manager, err := NewAccessTokenManager(key, "issuer", "audience", time.Minute)
	if err != nil {
		t.Fatal(err)
	}

	validHeader := `{"alg":"HS256","typ":"JWT"}`
	validClaims := `{"sub":"user-123","role":"customer","iss":"issuer","aud":"audience","iat":` + fmt.Sprint(time.Now().Unix()) + `,"exp":` + fmt.Sprint(time.Now().Add(time.Minute).Unix()) + `,"jti":"token-id"}`
	tests := []struct {
		name   string
		header string
		claims string
	}{
		{"duplicate algorithm", `{"alg":"HS256","alg":"none","typ":"JWT"}`, validClaims},
		{"case-variant algorithm", `{"alg":"HS256","ALG":"none","typ":"JWT"}`, validClaims},
		{"unknown header field", `{"alg":"HS256","typ":"JWT","kid":"other"}`, validClaims},
		{"duplicate subject", validHeader, strings.Replace(validClaims, `"sub":"user-123"`, `"sub":"user-123","sub":"attacker"`, 1)},
		{"case-variant subject", validHeader, strings.Replace(validClaims, `"sub":"user-123"`, `"sub":"user-123","SUB":"attacker"`, 1)},
		{"unknown claim", validHeader, strings.TrimSuffix(validClaims, "}") + `,"admin":true}`},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			token := signTestToken(key, test.header, test.claims)
			if _, err := manager.Validate(token); err == nil {
				t.Fatal("ambiguous or unknown token JSON was accepted")
			}
		})
	}
}

func TestAccessTokenRejectsUnsupportedRoles(t *testing.T) {
	key := []byte(strings.Repeat("s", 32))
	manager, err := NewAccessTokenManager(key, "issuer", "audience", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := manager.Issue("user-123", "superuser"); err == nil {
		t.Fatal("unsupported role was issued")
	}

	claims := `{"sub":"user-123","role":"superuser","iss":"issuer","aud":"audience","iat":` + fmt.Sprint(time.Now().Unix()) + `,"exp":` + fmt.Sprint(time.Now().Add(time.Minute).Unix()) + `,"jti":"token-id"}`
	token := signTestToken(key, `{"alg":"HS256","typ":"JWT"}`, claims)
	if _, err := manager.Validate(token); err == nil {
		t.Fatal("unsupported role was accepted")
	}
}

func signTestToken(key []byte, header, claims string) string {
	encodedHeader := base64.RawURLEncoding.EncodeToString([]byte(header))
	encodedClaims := base64.RawURLEncoding.EncodeToString([]byte(claims))
	unsigned := encodedHeader + "." + encodedClaims
	mac := hmac.New(sha256.New, key)
	_, _ = mac.Write([]byte(unsigned))
	return unsigned + "." + base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}
