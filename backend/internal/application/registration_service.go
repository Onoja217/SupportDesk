package application

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"strings"

	"github.com/Onoja217/SupportDesk/backend/internal/auth"
	"github.com/Onoja217/SupportDesk/backend/internal/domain"
	"github.com/Onoja217/SupportDesk/backend/internal/ports"
)

var (
	ErrInvalidRegistrationEmail       = errors.New("registration email is invalid")
	ErrEmailAlreadyRegistered         = errors.New("email is already registered")
	ErrRegistrationIDUnavailable      = errors.New("registration ID generator is unavailable")
	ErrRegistrationHasherUnavailable  = errors.New("password hasher is unavailable")
)

type UserIDGenerator func() (domain.ID, error)
type PasswordHasher func(password string) (string, error)

// RegistrationService creates customer accounts. Public registration never accepts
// a role from the caller; privileged roles require a separate administrative flow.
type RegistrationService struct {
	repository ports.UserRepository
	hash       PasswordHasher
	newID      UserIDGenerator
}

func NewRegistrationService(repository ports.UserRepository, hash PasswordHasher, newID UserIDGenerator) *RegistrationService {
	return &RegistrationService{repository: repository, hash: hash, newID: newID}
}

// Register creates a customer account using a normalized email and an Argon2id
// password hash. The repository must enforce email uniqueness atomically.
func (s *RegistrationService) Register(ctx context.Context, email, password string) (domain.User, error) {
	normalizedEmail, err := normalizeRegistrationEmail(email)
	if err != nil {
		return domain.User{}, err
	}
	if s.repository == nil {
		return domain.User{}, errors.New("user repository is unavailable")
	}
	if s.hash == nil {
		return domain.User{}, ErrRegistrationHasherUnavailable
	}
	if s.newID == nil {
		return domain.User{}, ErrRegistrationIDUnavailable
	}

	passwordHash, err := s.hash(password)
	if err != nil {
		return domain.User{}, fmt.Errorf("hash registration password: %w", err)
	}
	if passwordHash == "" {
		return domain.User{}, errors.New("password hasher returned an empty hash")
	}

	id, err := s.newID()
	if err != nil {
		return domain.User{}, fmt.Errorf("generate user ID: %w", err)
	}
	if id == "" {
		return domain.User{}, ErrRegistrationIDUnavailable
	}

	user := domain.User{
		ID:           id,
		Email:        normalizedEmail,
		PasswordHash: passwordHash,
		Role:         domain.RoleCustomer,
	}
	if err := s.repository.Create(ctx, user); err != nil {
		if errors.Is(err, ports.ErrEmailAlreadyExists) {
			return domain.User{}, ErrEmailAlreadyRegistered
		}
		return domain.User{}, fmt.Errorf("persist registered user: %w", err)
	}
	return user, nil
}

func normalizeRegistrationEmail(email string) (string, error) {
	normalized := strings.ToLower(strings.TrimSpace(email))
	if normalized == "" || len(normalized) > 254 || strings.ContainsAny(normalized, "\r\n") {
		return "", ErrInvalidRegistrationEmail
	}
	address, err := mail.ParseAddress(normalized)
	if err != nil || address.Address != normalized {
		return "", ErrInvalidRegistrationEmail
	}
	return normalized, nil
}

// HashRegistrationPassword is the production password hasher for registration.
// It keeps the application service wired to the reviewed Argon2id implementation.
func HashRegistrationPassword(password string) (string, error) {
	return auth.HashPassword(password)
}
