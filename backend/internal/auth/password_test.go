package auth

import (
	"strings"
	"testing"
)

func TestHashPasswordCreatesDistinctSaltsAndVerifies(t *testing.T) {
	const password = "correct horse battery staple"

	first, err := HashPassword(password)
	if err != nil {
		t.Fatalf("HashPassword() error = %v", err)
	}
	second, err := HashPassword(password)
	if err != nil {
		t.Fatalf("HashPassword() second call error = %v", err)
	}

	if first == second {
		t.Fatal("HashPassword() returned identical hashes; expected independent random salts")
	}
	if !strings.HasPrefix(first, "$argon2id$v=19$m=19456,t=2,p=1$") {
		t.Fatalf("HashPassword() returned an unexpected PHC format: %q", first)
	}
	if !VerifyPassword(first, password) {
		t.Fatal("VerifyPassword() rejected the password used to create the hash")
	}
	if VerifyPassword(first, "incorrect password") {
		t.Fatal("VerifyPassword() accepted an incorrect password")
	}
}

func TestHashPasswordRejectsUnsupportedInputs(t *testing.T) {
	tests := []struct {
		name     string
		password string
		wantErr  error
	}{
		{name: "empty", password: "", wantErr: ErrEmptyPassword},
		{name: "too long", password: strings.Repeat("x", maxPasswordBytes+1), wantErr: ErrPasswordTooLong},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if _, err := HashPassword(test.password); err != test.wantErr {
				t.Fatalf("HashPassword() error = %v, want %v", err, test.wantErr)
			}
		})
	}
}

func TestVerifyPasswordRejectsMalformedOrUnsupportedHashes(t *testing.T) {
	const password = "correct horse battery staple"

	tests := []string{
		"",
		"plaintext",
		"$argon2i$v=19$m=19456,t=2,p=1$c2FsdA$aGFzaA",
		"$argon2id$v=18$m=19456,t=2,p=1$c2FsdA$aGFzaA",
		"$argon2id$v=19$m=999999999,t=2,p=1$c2FsdA$aGFzaA",
		"$argon2id$v=19$m=19456,t=2,p=1$not-base64$not-base64",
	}

	for _, encoded := range tests {
		if VerifyPassword(encoded, password) {
			t.Errorf("VerifyPassword(%q, password) = true, want false", encoded)
		}
	}
}

func TestVerifyPasswordRejectsOversizedPassword(t *testing.T) {
	hash, err := HashPassword("valid password")
	if err != nil {
		t.Fatalf("HashPassword() error = %v", err)
	}

	if VerifyPassword(hash, strings.Repeat("x", maxPasswordBytes+1)) {
		t.Fatal("VerifyPassword() accepted an oversized password")
	}
}
