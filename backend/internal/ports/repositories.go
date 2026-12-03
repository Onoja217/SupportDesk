package ports

import (
	"context"
	"errors"

	"github.com/Onoja217/SupportDesk/backend/internal/domain"
)

var (
	ErrEmailAlreadyExists = errors.New("user email already exists")
	ErrUserNotFound       = errors.New("user not found")
)

type UserRepository interface {
	Create(ctx context.Context, user domain.User) error
	GetByID(ctx context.Context, id domain.ID) (domain.User, error)
	GetByEmail(ctx context.Context, email string) (domain.User, error)
}

type TicketRepository interface {
	Create(ctx context.Context, ticket domain.Ticket) error
	GetByID(ctx context.Context, id domain.ID) (domain.Ticket, error)
	ListByCustomer(ctx context.Context, customerID domain.ID, limit, offset int) ([]domain.Ticket, error)
	ListAll(ctx context.Context, limit, offset int) ([]domain.Ticket, error)
	Update(ctx context.Context, ticket domain.Ticket) error
}
