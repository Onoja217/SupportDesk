package postgres

import (
	"context"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Onoja217/SupportDesk/backend/internal/domain"
	"github.com/Onoja217/SupportDesk/backend/internal/ports"
)

func TestUserRepositoryCreateAndGet(t *testing.T) {
	pool := integrationPool(t)
	repository := NewUserRepository(pool)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	suffix := fmt.Sprintf("%d", time.Now().UnixNano())
	user := domain.User{
		ID: domain.ID("repository-test-" + suffix), Email: "Repository-" + suffix + "@Example.com",
		PasswordHash: "synthetic-argon2id-hash", Role: domain.RoleCustomer,
	}
	if err := repository.Create(ctx, user); err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	got, err := repository.GetByID(ctx, user.ID)
	if err != nil {
		t.Fatalf("GetByID() error = %v", err)
	}
	if got.ID != user.ID || got.Email != user.Email || got.PasswordHash != user.PasswordHash || got.Role != user.Role {
		t.Fatalf("GetByID() = %+v, want %+v", got, user)
	}

	byEmail, err := repository.GetByEmail(ctx, user.Email)
	if err != nil {
		t.Fatalf("GetByEmail() error = %v", err)
	}
	if byEmail.ID != user.ID {
		t.Fatalf("GetByEmail() ID = %q, want %q", byEmail.ID, user.ID)
	}
}

func TestUserRepositoryEnforcesCaseInsensitiveEmailUniqueness(t *testing.T) {
	pool := integrationPool(t)
	repository := NewUserRepository(pool)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	suffix := fmt.Sprintf("%d", time.Now().UnixNano())
	first := domain.User{
		ID: domain.ID("duplicate-first-" + suffix), Email: "duplicate-" + suffix + "@example.com",
		PasswordHash: "synthetic-hash", Role: domain.RoleCustomer,
	}
	second := domain.User{
		ID: domain.ID("duplicate-second-" + suffix), Email: "DUPLICATE-" + suffix + "@EXAMPLE.COM",
		PasswordHash: "synthetic-hash", Role: domain.RoleCustomer,
	}
	if err := repository.Create(ctx, first); err != nil {
		t.Fatalf("first Create() error = %v", err)
	}
	if err := repository.Create(ctx, second); !errors.Is(err, ports.ErrEmailAlreadyExists) {
		t.Fatalf("duplicate Create() error = %v, want ErrEmailAlreadyExists", err)
	}
}

func integrationPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		t.Skip("DATABASE_URL is not set; PostgreSQL integration test requires a disposable database")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		t.Fatalf("create PostgreSQL pool: %v", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		t.Fatalf("ping PostgreSQL: %v", err)
	}
	t.Cleanup(pool.Close)
	return pool
}
