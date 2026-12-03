package application

import (
	"context"
	"errors"
	"fmt"

	"github.com/Onoja217/SupportDesk/backend/internal/domain"
	"github.com/Onoja217/SupportDesk/backend/internal/ports"
)

var (
	ErrForbidden           = errors.New("actor is not authorized for this ticket operation")
	ErrInvalidActor        = errors.New("authenticated actor is invalid")
	ErrInvalidTransition   = errors.New("ticket status transition is not allowed")
	ErrTicketIDUnavailable = errors.New("ticket ID generator is unavailable")
)

// TicketIDGenerator supplies unique identifiers without coupling the application layer
// to a particular UUID implementation.
type TicketIDGenerator func() (domain.ID, error)

// TicketService implements ticket use cases and keeps ownership checks out of HTTP handlers.
type TicketService struct {
	repository ports.TicketRepository
	newID      TicketIDGenerator
}

func NewTicketService(repository ports.TicketRepository, newID TicketIDGenerator) *TicketService {
	return &TicketService{repository: repository, newID: newID}
}

func (s *TicketService) CreateForActor(ctx context.Context, actor domain.User, subject, description string) (domain.Ticket, error) {
	if !validActor(actor) {
		return domain.Ticket{}, ErrInvalidActor
	}
	if actor.Role != domain.RoleCustomer {
		return domain.Ticket{}, ErrForbidden
	}
	if s.newID == nil {
		return domain.Ticket{}, ErrTicketIDUnavailable
	}
	id, err := s.newID()
	if err != nil {
		return domain.Ticket{}, fmt.Errorf("generate ticket ID: %w", err)
	}
	if id == "" {
		return domain.Ticket{}, ErrTicketIDUnavailable
	}

	ticket := domain.Ticket{
		ID:          id,
		CustomerID:  actor.ID,
		Subject:     subject,
		Description: description,
		Status:      domain.TicketStatusOpen,
	}
	if err := s.repository.Create(ctx, ticket); err != nil {
		return domain.Ticket{}, fmt.Errorf("create ticket: %w", err)
	}
	return ticket, nil
}

func (s *TicketService) GetForActor(ctx context.Context, actor domain.User, ticketID domain.ID) (domain.Ticket, error) {
	if !validActor(actor) {
		return domain.Ticket{}, ErrInvalidActor
	}
	ticket, err := s.repository.GetByID(ctx, ticketID)
	if err != nil {
		return domain.Ticket{}, err
	}
	if actor.Role == domain.RoleCustomer {
		if ticket.CustomerID != actor.ID {
			return domain.Ticket{}, ErrForbidden
		}
		return ticket, nil
	}
	// Agent access stays closed until ticket assignment and team-scoping rules exist.
	if actor.Role != domain.RoleAdmin {
		return domain.Ticket{}, ErrForbidden
	}
	return ticket, nil
}

func (s *TicketService) ListForActor(ctx context.Context, actor domain.User, limit, offset int) ([]domain.Ticket, error) {
	if !validActor(actor) {
		return nil, ErrInvalidActor
	}
	if actor.Role == domain.RoleCustomer {
		return s.repository.ListByCustomer(ctx, actor.ID, limit, offset)
	}
	if actor.Role == domain.RoleAdmin {
		return s.repository.ListAll(ctx, limit, offset)
	}
	// Unscoped agent queues are not exposed before assignment/team rules are defined.
	return nil, ErrForbidden
}

func (s *TicketService) TransitionStatus(ctx context.Context, actor domain.User, ticketID domain.ID, next domain.TicketStatus) (domain.Ticket, error) {
	if !validActor(actor) {
		return domain.Ticket{}, ErrInvalidActor
	}
	// Status changes remain admin-only until agent assignment rules are implemented.
	if actor.Role != domain.RoleAdmin {
		return domain.Ticket{}, ErrForbidden
	}
	if !next.IsValid() {
		return domain.Ticket{}, ErrInvalidTransition
	}

	ticket, err := s.repository.GetByID(ctx, ticketID)
	if err != nil {
		return domain.Ticket{}, err
	}
	if !ticket.Status.CanTransitionTo(next) {
		return domain.Ticket{}, ErrInvalidTransition
	}
	ticket.Status = next
	if err := s.repository.Update(ctx, ticket); err != nil {
		return domain.Ticket{}, fmt.Errorf("update ticket status: %w", err)
	}
	return ticket, nil
}

func validActor(actor domain.User) bool {
	return actor.ID != "" && actor.Role.IsValid()
}
