package ports

import (
	"context"

	"github.com/Onoja217/SupportDesk/backend/internal/domain"
)

// TicketService is the application boundary used by HTTP handlers.
// Implementations must authorize actor access before returning or changing ticket data.
type TicketService interface {
	CreateForCustomer(ctx context.Context, customerID domain.ID, subject, description string) (domain.Ticket, error)
	GetForActor(ctx context.Context, actor domain.User, ticketID domain.ID) (domain.Ticket, error)
	ListForActor(ctx context.Context, actor domain.User, limit, offset int) ([]domain.Ticket, error)
	TransitionStatus(ctx context.Context, actor domain.User, ticketID domain.ID, next domain.TicketStatus) (domain.Ticket, error)
}
