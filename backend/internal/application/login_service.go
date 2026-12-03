package application

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/Onoja217/SupportDesk/backend/internal/auth"
	"github.com/Onoja217/SupportDesk/backend/internal/domain"
	"github.com/Onoja217/SupportDesk/backend/internal/ports"
)

var ErrInvalidCredentials = errors.New("invalid email or password")

type PasswordVerifier func(encodedHash, password string) bool

type AccessTokenIssuer interface {
	Issue(subject, role string) (string, error)
}

type LoginService struct {
	repository ports.UserRepository
	verify     PasswordVerifier
	tokens     AccessTokenIssuer
}

func NewLoginService(repository ports.UserRepository, verify PasswordVerifier, tokens AccessTokenIssuer) *LoginService {
	return &LoginService{repository: repository, verify: verify, tokens: tokens}
}

type LoginResult struct {
	User        domain.User
	AccessToken string
}

func (s *LoginService) Login(ctx context.Context, email, password string) (LoginResult, error) {
	if s == nil || s.repository == nil || s.verify == nil || s.tokens == nil {
		return LoginResult{}, errors.New("login service is unavailable")
	}
	email = strings.ToLower(strings.TrimSpace(email))
	if email == "" || len(email) > 254 || password == "" || len(password) > 1024 {
		return LoginResult{}, ErrInvalidCredentials
	}
	user, err := s.repository.GetByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, ports.ErrUserNotFound) {
			// Match the expensive Argon2id work for existing users to reduce email enumeration by timing.
			_ = s.verify(auth.DummyPasswordHash, password)
			return LoginResult{}, ErrInvalidCredentials
		}
		return LoginResult{}, fmt.Errorf("load login user: %w", err)
	}
	if !s.verify(user.PasswordHash, password) {
		return LoginResult{}, ErrInvalidCredentials
	}
	token, err := s.tokens.Issue(string(user.ID), string(user.Role))
	if err != nil {
		return LoginResult{}, fmt.Errorf("issue access token: %w", err)
	}
	return LoginResult{User: user, AccessToken: token}, nil
}

func VerifyLoginPassword(encodedHash, password string) bool {
	return auth.VerifyPassword(encodedHash, password)
}
