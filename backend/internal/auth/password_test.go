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
	if len(first) != maxEncodedPasswordHashBytes {
		t.Fatalf("HashPassword() hash length = %d, want %d", len(first), maxEncodedPasswordHashBytes)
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

	tests := []struct {
		name  string
		hash  string
	}{
		{name: "empty", hash: ""},
		{name: "plaintext", hash: "plaintext"},
		{name: "wrong algorithm", hash: "$argon2i$v=19$m=19456,t=2,p=1$c2FsdA$aGFzaA"},
		{name: "wrong version", hash: "$argon2id$v=18$m=19456,t=2,p=1$c2FsdA$aGFzaA"},
		{name: "unsupported memory", hash: "$argon2id$v=19$m=999999999,t=2,p=1$c2FsdA$aGFzaA"},
		{name: "unsupported iterations", hash: "$argon2id$v=19$m=19456,t=3,p=1$c2FsdA$aGFzaA"},
		{name: "unsupported parallelism", hash: "$argon2id$v=19$m=19456,t=2,p=2$c2FsdA$aGFzaA"},
		{name: "invalid base64", hash: "$argon2id$v=19$m=19456,t=2,p=1$not-base64$not-base64"},
		{name: "wrong salt length", hash: "$argon2id$v=19$m=19456,t=2,p=1$" + strings.Repeat("A", 20) + "$" + strings.Repeat("A", 43)},
		{name: "wrong key length", hash: "$argon2id$v=19$m=19456,t=2,p=1$" + strings.Repeat("A", 22) + "$" + strings.Repeat("A", 42)},
		{name: "oversized encoded hash", hash: strings.Repeat("A", maxEncodedPasswordHashBytes+1)},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if VerifyPassword(test.hash, password) {
				t.Fatal("VerifyPassword() = true, want false")
			}
		})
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
