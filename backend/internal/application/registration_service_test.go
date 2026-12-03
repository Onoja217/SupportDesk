package application

import (
	"context"
	"errors"
	"testing"

	"github.com/Onoja217/SupportDesk/backend/internal/domain"
	"github.com/Onoja217/SupportDesk/backend/internal/ports"
)

type userRepositoryStub struct {
	created     domain.User
	createErr   error
	createCalls int
}

func (r *userRepositoryStub) Create(_ context.Context, user domain.User) error {
	r.createCalls++
	r.created = user
	return r.createErr
}

func (r *userRepositoryStub) GetByID(context.Context, domain.ID) (domain.User, error) {
	return domain.User{}, errors.New("not implemented")
}

func (r *userRepositoryStub) GetByEmail(context.Context, string) (domain.User, error) {
	return domain.User{}, errors.New("not implemented")
}

func newRegistrationTestService(repo *userRepositoryStub, hash PasswordHasher, id UserIDGenerator) *RegistrationService {
	return NewRegistrationService(repo, hash, id)
}

func testPasswordHasher(password string) (string, error) {
	if password == "" {
		return "", errors.New("empty password")
	}
	return "test-hash:" + password, nil
}

func testUserID() (domain.ID, error) {
	return domain.ID("user-123"), nil
}

func TestRegistrationCreatesCustomerWithNormalizedEmailAndHash(t *testing.T) {
	repo := &userRepositoryStub{}
	service := newRegistrationTestService(repo, testPasswordHasher, testUserID)

	user, err := service.Register(context.Background(), "  CUSTOMER@Example.COM ", "correct horse battery staple")
	if err != nil {
		t.Fatalf("Register() error = %v", err)
	}
	if user.Email != "customer@example.com" {
		t.Fatalf("email = %q, want normalized email", user.Email)
	}
	if user.PasswordHash != "test-hash:correct horse battery staple" {
		t.Fatalf("password hash = %q, want hasher output", user.PasswordHash)
	}
	if user.PasswordHash == "correct horse battery staple" {
		t.Fatal("plaintext password was stored")
	}
	if user.Role != domain.RoleCustomer {
		t.Fatalf("role = %q, want customer", user.Role)
	}
	if repo.createCalls != 1 || repo.created != user {
		t.Fatalf("repository Create calls/user = %d/%+v, want one call with registered user", repo.createCalls, repo.created)
	}
}

func TestRegistrationRejectsInvalidEmailBeforeHashing(t *testing.T) {
	repo := &userRepositoryStub{}
	hashCalls := 0
	hasher := func(string) (string, error) {
		hashCalls++
		return "hash", nil
	}
	service := newRegistrationTestService(repo, hasher, testUserID)

	for _, email := range []string{"", "not-an-email", "Name <person@example.com>", "person@example.com\r\nBcc:x@y.com"} {
		if _, err := service.Register(context.Background(), email, "password"); !errors.Is(err, ErrInvalidRegistrationEmail) {
			t.Errorf("Register(%q) error = %v, want ErrInvalidRegistrationEmail", email, err)
		}
	}
	if hashCalls != 0 || repo.createCalls != 0 {
		t.Fatalf("invalid email reached hasher/repository: hash calls=%d, create calls=%d", hashCalls, repo.createCalls)
	}
}

func TestRegistrationDoesNotAllowCallerToChoosePrivilegedRole(t *testing.T) {
	repo := &userRepositoryStub{}
	service := newRegistrationTestService(repo, testPasswordHasher, testUserID)

	user, err := service.Register(context.Background(), "customer@example.com", "password")
	if err != nil {
		t.Fatalf("Register() error = %v", err)
	}
	if user.Role != domain.RoleCustomer {
		t.Fatalf("public registration role = %q, want customer", user.Role)
	}
}

func TestRegistrationMapsDuplicateEmailFromRepository(t *testing.T) {
	repo := &userRepositoryStub{createErr: ports.ErrEmailAlreadyExists}
	service := newRegistrationTestService(repo, testPasswordHasher, testUserID)

	if _, err := service.Register(context.Background(), "customer@example.com", "password"); !errors.Is(err, ErrEmailAlreadyRegistered) {
		t.Fatalf("Register() error = %v, want ErrEmailAlreadyRegistered", err)
	}
}

func TestRegistrationPropagatesHasherAndIDErrors(t *testing.T) {
	hashErr := errors.New("hash failed")
	repo := &userRepositoryStub{}
	service := newRegistrationTestService(repo, func(string) (string, error) {
		return "", hashErr
	}, testUserID)
	if _, err := service.Register(context.Background(), "customer@example.com", "password"); !errors.Is(err, hashErr) {
		t.Fatalf("Register() error = %v, want wrapped hash error", err)
	}
	if repo.createCalls != 0 {
		t.Fatal("repository called after password hashing failed")
	}

	idErr := errors.New("ID source failed")
	service = newRegistrationTestService(repo, testPasswordHasher, func() (domain.ID, error) {
		return "", idErr
	})
	if _, err := service.Register(context.Background(), "customer@example.com", "password"); !errors.Is(err, idErr) {
		t.Fatalf("Register() error = %v, want wrapped ID error", err)
	}
	if repo.createCalls != 0 {
		t.Fatal("repository called after ID generation failed")
	}
}

func TestRegistrationRequiresDependencies(t *testing.T) {
	repo := &userRepositoryStub{}
	if _, err := NewRegistrationService(repo, nil, testUserID).Register(context.Background(), "customer@example.com", "password"); !errors.Is(err, ErrRegistrationHasherUnavailable) {
		t.Fatalf("missing hasher error = %v", err)
	}
	if _, err := NewRegistrationService(repo, testPasswordHasher, nil).Register(context.Background(), "customer@example.com", "password"); !errors.Is(err, ErrRegistrationIDUnavailable) {
		t.Fatalf("missing ID generator error = %v", err)
	}
	if _, err := NewRegistrationService(nil, testPasswordHasher, testUserID).Register(context.Background(), "customer@example.com", "password"); err == nil {
		t.Fatal("missing repository was accepted")
	}
}

func TestRegistrationPropagatesRepositoryFailure(t *testing.T) {
	storageErr := errors.New("database unavailable")
	repo := &userRepositoryStub{createErr: storageErr}
	service := newRegistrationTestService(repo, testPasswordHasher, testUserID)

	if _, err := service.Register(context.Background(), "customer@example.com", "password"); !errors.Is(err, storageErr) {
		t.Fatalf("Register() error = %v, want wrapped repository error", err)
	}
}
