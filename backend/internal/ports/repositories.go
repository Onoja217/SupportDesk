package ports

import (
	"context"
	"errors"

	"github.com/Onoja217/SupportDesk/backend/internal/domain"
)

var (
	// ErrEmailAlreadyExists must be returned by UserRepository.Create when the
	// normalized email conflicts with an existing user. The database constraint
	// remains the final authority for concurrent registration attempts.
	ErrEmailAlreadyExists = errors.New("user email already exists")
)

// UserRepository defines persistence operations required by user-facing use cases.
// Authorization decisions remain in application services, not in HTTP handlers.
type UserRepository interface {
	Create(ctx context.Context, user domain.User) error
	GetByID(ctx context.Context, id domain.ID) (domain.User, error)
	GetByEmail(ctx context.Context, email string) (domain.User, error)
}

// TicketRepository exposes the persistence operations required by ticket use cases.
// Agent queues and team-scoped queries can be refined after support-team rules are settled.
type TicketRepository interface {
	Create(ctx context.Context, ticket domain.Ticket) error
	GetByID(ctx context.Context, id domain.ID) (domain.Ticket, error)
	ListByCustomer(ctx context.Context, customerID domain.ID, limit, offset int) ([]domain.Ticket, error)
	ListAll(ctx context.Context, limit, offset int) ([]domain.Ticket, error)
	Update(ctx context.Context, ticket domain.Ticket) error
}
