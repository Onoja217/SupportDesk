package application

import (
	"context"
	"errors"
	"testing"

	"github.com/Onoja217/SupportDesk/backend/internal/auth"
	"github.com/Onoja217/SupportDesk/backend/internal/domain"
	"github.com/Onoja217/SupportDesk/backend/internal/ports"
)

type loginUserRepo struct {
	user domain.User
	err  error
}

func (r loginUserRepo) Create(context.Context, domain.User) error { return nil }
func (r loginUserRepo) GetByID(context.Context, domain.ID) (domain.User, error) {
	return r.user, nil
}
func (r loginUserRepo) GetByEmail(context.Context, string) (domain.User, error) {
	return r.user, r.err
}

type loginTokenStub struct {
	token string
	err   error
}

func (s loginTokenStub) Issue(string, string) (string, error) { return s.token, s.err }

func TestLoginServiceSuccess(t *testing.T) {
	user := domain.User{ID: "u-1", Email: "person@example.com", PasswordHash: "hash", Role: domain.RoleCustomer}
	service := NewLoginService(loginUserRepo{user: user}, func(hash, password string) bool {
		return hash == "hash" && password == "correct"
	}, loginTokenStub{token: "signed-token"})

	got, err := service.Login(context.Background(), " PERSON@example.com ", "correct")
	if err != nil {
		t.Fatalf("Login() error = %v", err)
	}
	if got.AccessToken != "signed-token" || got.User.ID != user.ID {
		t.Fatalf("unexpected login result: %#v", got)
	}
}

func TestLoginServiceRunsPasswordVerifierForUnknownUser(t *testing.T) {
	called := false
	service := NewLoginService(loginUserRepo{err: ports.ErrUserNotFound}, func(hash, password string) bool {
		called = true
		if hash != auth.DummyPasswordHash || password != "password" {
			t.Fatalf("dummy verification received hash=%q password=%q", hash, password)
		}
		return false
	}, loginTokenStub{})
	_, err := service.Login(context.Background(), "missing@example.com", "password")
	if !errors.Is(err, ErrInvalidCredentials) || !called {
		t.Fatalf("Login() error=%v, verifier called=%v", err, called)
	}
}

func TestLoginServiceHidesUnknownUserAndWrongPassword(t *testing.T) {
	unknown := NewLoginService(loginUserRepo{err: ports.ErrUserNotFound}, func(string, string) bool {
		return false
	}, loginTokenStub{token: "unused"})
	_, unknownErr := unknown.Login(context.Background(), "missing@example.com", "password")

	existing := NewLoginService(loginUserRepo{user: domain.User{PasswordHash: "hash"}}, func(string, string) bool {
		return false
	}, loginTokenStub{token: "unused"})
	_, wrongErr := existing.Login(context.Background(), "person@example.com", "wrong")

	if !errors.Is(unknownErr, ErrInvalidCredentials) || !errors.Is(wrongErr, ErrInvalidCredentials) {
		t.Fatalf("credential errors differ: unknown=%v wrong=%v", unknownErr, wrongErr)
	}
}

func TestLoginServicePropagatesTokenIssuanceFailure(t *testing.T) {
	user := domain.User{ID: "u-1", Email: "person@example.com", PasswordHash: "hash", Role: domain.RoleCustomer}
	issueErr := errors.New("signing key unavailable")
	service := NewLoginService(loginUserRepo{user: user}, func(hash, password string) bool {
		return hash == "hash" && password == "correct"
	}, loginTokenStub{err: issueErr})

	got, err := service.Login(context.Background(), "person@example.com", "correct")
	if !errors.Is(err, issueErr) {
		t.Fatalf("Login() error = %v, want wrapped token issuance error", err)
	}
	if got.AccessToken != "" || got.User.ID != "" {
		t.Fatalf("Login() returned a success result after token issuance failed: %#v", got)
	}
}

func TestLoginServicePropagatesStorageFailure(t *testing.T) {
	service := NewLoginService(loginUserRepo{err: errors.New("database unavailable")}, func(string, string) bool {
		return false
	}, loginTokenStub{})
	if _, err := service.Login(context.Background(), "person@example.com", "password"); err == nil {
		t.Fatal("expected storage error")
	}
}
