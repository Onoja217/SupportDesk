package auth

import (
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
