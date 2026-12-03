package ports

import (
	"context"

	"github.com/Onoja217/SupportDesk/backend/internal/domain"
)

// TicketService is the application boundary used by HTTP handlers.
// Every operation receives the authenticated actor; customer ownership is derived from that actor.
type TicketService interface {
	CreateForActor(ctx context.Context, actor domain.User, subject, description string) (domain.Ticket, error)
	GetForActor(ctx context.Context, actor domain.User, ticketID domain.ID) (domain.Ticket, error)
	ListForActor(ctx context.Context, actor domain.User, limit, offset int) ([]domain.Ticket, error)
	TransitionStatus(ctx context.Context, actor domain.User, ticketID domain.ID, next domain.TicketStatus) (domain.Ticket, error)
}
