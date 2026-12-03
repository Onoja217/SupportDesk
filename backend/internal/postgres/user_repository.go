package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Onoja217/SupportDesk/backend/internal/domain"
	"github.com/Onoja217/SupportDesk/backend/internal/ports"
)

// UserRepository persists user identities using PostgreSQL.
type UserRepository struct {
	pool *pgxpool.Pool
}

func NewUserRepository(pool *pgxpool.Pool) *UserRepository {
	return &UserRepository{pool: pool}
}

func (r *UserRepository) Create(ctx context.Context, user domain.User) error {
	if r == nil || r.pool == nil {
		return errors.New("user repository database is unavailable")
	}
	_, err := r.pool.Exec(ctx,
		`INSERT INTO users (id, email, password_hash, role) VALUES ($1, $2, $3, $4)`,
		string(user.ID), user.Email, user.PasswordHash, string(user.Role),
	)
	if err == nil {
		return nil
	}

	var postgresError *pgconn.PgError
	if errors.As(err, &postgresError) &&
		postgresError.Code == "23505" &&
		postgresError.ConstraintName == "users_email_lower_key" {
		return ports.ErrEmailAlreadyExists
	}
	return err
}

func (r *UserRepository) GetByID(ctx context.Context, id domain.ID) (domain.User, error) {
	if r == nil || r.pool == nil {
		return domain.User{}, errors.New("user repository database is unavailable")
	}
	return scanUser(r.pool.QueryRow(ctx,
		`SELECT id, email, password_hash, role FROM users WHERE id = $1`, string(id),
	))
}

func (r *UserRepository) GetByEmail(ctx context.Context, email string) (domain.User, error) {
	if r == nil || r.pool == nil {
		return domain.User{}, errors.New("user repository database is unavailable")
	}
	return scanUser(r.pool.QueryRow(ctx,
		`SELECT id, email, password_hash, role FROM users WHERE LOWER(email) = LOWER($1)`, email,
	))
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanUser(row rowScanner) (domain.User, error) {
	var user domain.User
	var id, role string
	if err := row.Scan(&id, &user.Email, &user.PasswordHash, &role); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.User{}, err
		}
		return domain.User{}, err
	}
	user.ID = domain.ID(id)
	user.Role = domain.UserRole(role)
	return user, nil
}
