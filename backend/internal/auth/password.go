package auth

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"io"
	"strings"

	"golang.org/x/crypto/argon2"
)

const (
	argon2Memory                uint32 = 19 * 1024
	argon2Iterations            uint32 = 2
	argon2Parallelism           uint8  = 1
	passwordSaltBytes                  = 16
	passwordKeyBytes                   = 32
	maxPasswordBytes                   = 1024
	maxEncodedPasswordHashBytes        = len("$argon2id$v=19$m=19456,t=2,p=1$") + 22 + 1 + 43
)

const DummyPasswordHash = "$argon2id$v=19$m=19456,t=2,p=1$AvZZjGukeDTY8gsf+YHUTg$4H7EE29iW/k0D00wpPP7i/wFpFJwRmnN5kPi5Ss00fk"

var (
	ErrEmptyPassword    = errors.New("password must not be empty")
	ErrPasswordTooLong  = errors.New("password exceeds the maximum supported length")
	ErrPasswordHashRand = errors.New("generate password salt")
)

// HashPassword returns a PHC-formatted Argon2id hash using a fresh random salt.
// The parameters meet OWASP's 19 MiB, two-iteration, single-lane minimum profile.
func HashPassword(password string) (string, error) {
	if password == "" {
		return "", ErrEmptyPassword
	}
	if len(password) > maxPasswordBytes {
		return "", ErrPasswordTooLong
	}

	salt := make([]byte, passwordSaltBytes)
	if _, err := io.ReadFull(rand.Reader, salt); err != nil {
		return "", errors.Join(ErrPasswordHashRand, err)
	}

	hash := argon2.IDKey(
		[]byte(password),
		salt,
		argon2Iterations,
		argon2Memory,
		argon2Parallelism,
		passwordKeyBytes,
	)

	encoding := base64.RawStdEncoding
	return "$argon2id$v=19$m=19456,t=2,p=1$" +
		encoding.EncodeToString(salt) + "$" +
		encoding.EncodeToString(hash), nil
}

// VerifyPassword compares a password with a PHC-formatted hash.
// Malformed or unsupported hashes fail closed without exposing parsing details.
func VerifyPassword(encodedHash, password string) bool {
	if password == "" || len(password) > maxPasswordBytes {
		return false
	}

	salt, expected, ok := decodePasswordHash(encodedHash)
	if !ok {
		return false
	}

	actual := argon2.IDKey(
		[]byte(password),
		salt,
		argon2Iterations,
		argon2Memory,
		argon2Parallelism,
		uint32(len(expected)),
	)

	return subtle.ConstantTimeCompare(actual, expected) == 1
}

func decodePasswordHash(encodedHash string) (salt, expected []byte, ok bool) {
	// Reject oversized input before Split or Base64 decoding can allocate
	// memory proportional to attacker-controlled input.
	if len(encodedHash) > maxEncodedPasswordHashBytes {
		return nil, nil, false
	}

	parts := strings.Split(encodedHash, "$")
	if len(parts) != 6 ||
		parts[0] != "" ||
		parts[1] != "argon2id" ||
		parts[2] != "v=19" ||
		parts[3] != "m=19456,t=2,p=1" {
		return nil, nil, false
	}

	encoding := base64.RawStdEncoding
	salt, err := encoding.DecodeString(parts[4])
	if err != nil || len(salt) != passwordSaltBytes {
		return nil, nil, false
	}

	expected, err = encoding.DecodeString(parts[5])
	if err != nil || len(expected) != passwordKeyBytes {
		return nil, nil, false
	}

	return salt, expected, true
}
