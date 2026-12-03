package auth

import (
	"bytes"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/Onoja217/SupportDesk/backend/internal/domain"
)

const MaxAccessTokenTTL = 15 * time.Minute

var (
	ErrInvalidToken      = errors.New("invalid access token")
	ErrInvalidSigningKey = errors.New("access token signing key must contain at least 32 bytes")
)

type AccessTokenClaims struct {
	Subject   string `json:"sub"`
	Role      string `json:"role"`
	Issuer    string `json:"iss"`
	Audience  string `json:"aud"`
	IssuedAt  int64  `json:"iat"`
	ExpiresAt int64  `json:"exp"`
	TokenID   string `json:"jti"`
}

type accessTokenHeader struct {
	Algorithm string `json:"alg"`
	Type      string `json:"typ"`
}

type AccessTokenManager struct {
	key      []byte
	issuer   string
	audience string
	ttl      time.Duration
	now      func() time.Time
}

func NewAccessTokenManager(key []byte, issuer, audience string, ttl time.Duration) (*AccessTokenManager, error) {
	if len(key) < 32 {
		return nil, ErrInvalidSigningKey
	}
	if strings.TrimSpace(issuer) == "" || strings.TrimSpace(audience) == "" || ttl <= 0 || ttl > MaxAccessTokenTTL {
		return nil, errors.New("invalid access token configuration")
	}
	return &AccessTokenManager{key: append([]byte(nil), key...), issuer: issuer, audience: audience, ttl: ttl, now: time.Now}, nil
}

func (m *AccessTokenManager) Issue(subject, role string) (string, error) {
	if m == nil || len(m.key) < 32 || strings.TrimSpace(subject) == "" || !domain.UserRole(role).IsValid() {
		return "", errors.New("access token manager or claims are invalid")
	}
	now := m.now().UTC()
	jti := make([]byte, 16)
	if _, err := rand.Read(jti); err != nil {
		return "", fmt.Errorf("generate token ID: %w", err)
	}
	claims := AccessTokenClaims{Subject: subject, Role: role, Issuer: m.issuer, Audience: m.audience, IssuedAt: now.Unix(), ExpiresAt: now.Add(m.ttl).Unix(), TokenID: base64.RawURLEncoding.EncodeToString(jti)}
	header, _ := json.Marshal(map[string]string{"alg": "HS256", "typ": "JWT"})
	payload, err := json.Marshal(claims)
	if err != nil {
		return "", err
	}
	unsigned := base64.RawURLEncoding.EncodeToString(header) + "." + base64.RawURLEncoding.EncodeToString(payload)
	mac := hmac.New(sha256.New, m.key)
	_, _ = mac.Write([]byte(unsigned))
	return unsigned + "." + base64.RawURLEncoding.EncodeToString(mac.Sum(nil)), nil
}

func (m *AccessTokenManager) Validate(token string) (AccessTokenClaims, error) {
	if m == nil || len(m.key) < 32 || len(token) == 0 || len(token) > 4096 {
		return AccessTokenClaims{}, ErrInvalidToken
	}
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return AccessTokenClaims{}, ErrInvalidToken
	}
	headerBytes, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return AccessTokenClaims{}, ErrInvalidToken
	}
	var header accessTokenHeader
	if decodeStrictJSONObject(headerBytes, &header, "alg", "typ") != nil || header.Algorithm != "HS256" || header.Type != "JWT" {
		return AccessTokenClaims{}, ErrInvalidToken
	}
	unsigned := parts[0] + "." + parts[1]
	mac := hmac.New(sha256.New, m.key)
	_, _ = mac.Write([]byte(unsigned))
	signature, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil || !hmac.Equal(signature, mac.Sum(nil)) {
		return AccessTokenClaims{}, ErrInvalidToken
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return AccessTokenClaims{}, ErrInvalidToken
	}
	var claims AccessTokenClaims
	if decodeStrictJSONObject(payload, &claims, "sub", "role", "iss", "aud", "iat", "exp", "jti") != nil {
		return AccessTokenClaims{}, ErrInvalidToken
	}
	now := m.now().Unix()
	if claims.Subject == "" || !domain.UserRole(claims.Role).IsValid() || claims.TokenID == "" || claims.Issuer != m.issuer || claims.Audience != m.audience || claims.IssuedAt > now || claims.ExpiresAt <= now || claims.ExpiresAt <= claims.IssuedAt || claims.ExpiresAt-claims.IssuedAt > int64(MaxAccessTokenTTL.Seconds()) {
		return AccessTokenClaims{}, ErrInvalidToken
	}
	return claims, nil
}

// decodeStrictJSONObject rejects non-object JSON, keys outside the exact
// case-sensitive allowlist, duplicate top-level keys, and trailing JSON values. Token headers and claims
// are deliberately flat objects, so duplicate top-level detection covers all
// fields accepted by this token format.
func decodeStrictJSONObject(data []byte, dst any, allowedKeys ...string) error {
	scanner := json.NewDecoder(bytes.NewReader(data))
	opening, err := scanner.Token()
	if err != nil || opening != json.Delim('{') {
		return ErrInvalidToken
	}
	allowed := make(map[string]struct{}, len(allowedKeys))
	for _, key := range allowedKeys {
		allowed[key] = struct{}{}
	}
	seen := make(map[string]struct{})
	for scanner.More() {
		keyToken, err := scanner.Token()
		if err != nil {
			return ErrInvalidToken
		}
		key, ok := keyToken.(string)
		if !ok {
			return ErrInvalidToken
		}
		if _, ok := allowed[key]; !ok {
			return ErrInvalidToken
		}
		if _, exists := seen[key]; exists {
			return ErrInvalidToken
		}
		seen[key] = struct{}{}
		var value json.RawMessage
		if err := scanner.Decode(&value); err != nil {
			return ErrInvalidToken
		}
	}
	closing, err := scanner.Token()
	if err != nil || closing != json.Delim('}') {
		return ErrInvalidToken
	}
	if _, err := scanner.Token(); err != io.EOF {
		return ErrInvalidToken
	}

	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(dst); err != nil {
		return ErrInvalidToken
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		return ErrInvalidToken
	}
	return nil
}
