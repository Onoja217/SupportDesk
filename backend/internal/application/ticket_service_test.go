package application

import (
	"context"
	"errors"
	"testing"

	"github.com/Onoja217/SupportDesk/backend/internal/domain"
)

type ticketRepositoryStub struct {
	tickets        map[domain.ID]domain.Ticket
	getByIDCalls   int
	created        domain.Ticket
	listedCustomer domain.ID
	listAllCalled  bool
	updated        domain.Ticket
}

func (r *ticketRepositoryStub) Create(_ context.Context, ticket domain.Ticket) error {
	r.created = ticket
	if r.tickets == nil {
		r.tickets = make(map[domain.ID]domain.Ticket)
	}
	r.tickets[ticket.ID] = ticket
	return nil
}

func (r *ticketRepositoryStub) GetByID(_ context.Context, id domain.ID) (domain.Ticket, error) {
	r.getByIDCalls++
	ticket, ok := r.tickets[id]
	if !ok {
		return domain.Ticket{}, errors.New("ticket not found")
	}
	return ticket, nil
}

func (r *ticketRepositoryStub) ListByCustomer(_ context.Context, customerID domain.ID, _, _ int) ([]domain.Ticket, error) {
	r.listedCustomer = customerID
	var result []domain.Ticket
	for _, ticket := range r.tickets {
		if ticket.CustomerID == customerID {
			result = append(result, ticket)
		}
	}
	return result, nil
}

func (r *ticketRepositoryStub) ListAll(_ context.Context, _, _ int) ([]domain.Ticket, error) {
	r.listAllCalled = true
	var result []domain.Ticket
	for _, ticket := range r.tickets {
		result = append(result, ticket)
	}
	return result, nil
}

func (r *ticketRepositoryStub) Update(_ context.Context, ticket domain.Ticket) error {
	r.updated = ticket
	r.tickets[ticket.ID] = ticket
	return nil
}

func newTestService(repo *ticketRepositoryStub) *TicketService {
	return NewTicketService(repo, func() (domain.ID, error) { return domain.ID("generated-ticket"), nil })
}

func TestCreateForActorDerivesCustomerOwnership(t *testing.T) {
	repo := &ticketRepositoryStub{}
	service := newTestService(repo)
	customer := domain.User{ID: "customer-1", Role: domain.RoleCustomer}

	ticket, err := service.CreateForActor(context.Background(), customer, "Cannot sign in", "Login fails")
	if err != nil {
		t.Fatalf("CreateForActor() error = %v", err)
	}
	if ticket.CustomerID != customer.ID || repo.created.CustomerID != customer.ID {
		t.Fatalf("ticket ownership = %q, want authenticated customer %q", ticket.CustomerID, customer.ID)
	}
}

func TestCreateForActorRejectsNonCustomer(t *testing.T) {
	repo := &ticketRepositoryStub{}
	service := newTestService(repo)
	agent := domain.User{ID: "agent-1", Role: domain.RoleAgent}

	if _, err := service.CreateForActor(context.Background(), agent, "subject", "description"); !errors.Is(err, ErrForbidden) {
		t.Fatalf("CreateForActor() error = %v, want ErrForbidden", err)
	}
	if repo.created.ID != "" {
		t.Fatal("repository Create called for unauthorized actor")
	}
}

func TestCustomerCannotReadAnotherCustomersTicket(t *testing.T) {
	repo := &ticketRepositoryStub{tickets: map[domain.ID]domain.Ticket{
		"ticket-1": {ID: "ticket-1", CustomerID: "customer-2", Status: domain.TicketStatusOpen},
	}}
	service := newTestService(repo)
	customer := domain.User{ID: "customer-1", Role: domain.RoleCustomer}

	if _, err := service.GetForActor(context.Background(), customer, "ticket-1"); !errors.Is(err, ErrForbidden) {
		t.Fatalf("GetForActor() error = %v, want ErrForbidden", err)
	}
}

func TestCustomerListIsScopedToAuthenticatedCustomer(t *testing.T) {
	repo := &ticketRepositoryStub{}
	service := newTestService(repo)
	customer := domain.User{ID: "customer-1", Role: domain.RoleCustomer}

	if _, err := service.ListForActor(context.Background(), customer, 20, 0); err != nil {
		t.Fatalf("ListForActor() error = %v", err)
	}
	if repo.listedCustomer != customer.ID {
		t.Fatalf("repository customer ID = %q, want %q", repo.listedCustomer, customer.ID)
	}
	if repo.listAllCalled {
		t.Fatal("customer request used unscoped ListAll")
	}
}

func TestCustomerCannotTransitionTicketStatus(t *testing.T) {
	repo := &ticketRepositoryStub{tickets: map[domain.ID]domain.Ticket{
		"ticket-1": {ID: "ticket-1", CustomerID: "customer-1", Status: domain.TicketStatusOpen},
	}}
	service := newTestService(repo)
	customer := domain.User{ID: "customer-1", Role: domain.RoleCustomer}

	if _, err := service.TransitionStatus(context.Background(), customer, "ticket-1", domain.TicketStatusInProgress); !errors.Is(err, ErrForbidden) {
		t.Fatalf("TransitionStatus() error = %v, want ErrForbidden", err)
	}
	if repo.updated.ID != "" {
		t.Fatal("repository Update called for unauthorized actor")
	}
}

func TestAdminCanTransitionTicketStatus(t *testing.T) {
	repo := &ticketRepositoryStub{tickets: map[domain.ID]domain.Ticket{
		"ticket-1": {ID: "ticket-1", CustomerID: "customer-1", Status: domain.TicketStatusOpen},
	}}
	service := newTestService(repo)
	admin := domain.User{ID: "admin-1", Role: domain.RoleAdmin}

	ticket, err := service.TransitionStatus(context.Background(), admin, "ticket-1", domain.TicketStatusInProgress)
	if err != nil {
		t.Fatalf("TransitionStatus() error = %v", err)
	}
	if ticket.Status != domain.TicketStatusInProgress || repo.updated.Status != domain.TicketStatusInProgress {
		t.Fatalf("status = %q, want %q", ticket.Status, domain.TicketStatusInProgress)
	}
}

func TestAgentCannotReadUnassignedTicket(t *testing.T) {
	repo := &ticketRepositoryStub{tickets: map[domain.ID]domain.Ticket{
		"ticket-1": {ID: "ticket-1", CustomerID: "customer-1", Status: domain.TicketStatusOpen},
	}}
	service := newTestService(repo)
	agent := domain.User{ID: "agent-1", Role: domain.RoleAgent}

	if _, err := service.GetForActor(context.Background(), agent, "ticket-1"); !errors.Is(err, ErrForbidden) {
		t.Fatalf("GetForActor() error = %v, want ErrForbidden", err)
	}
	if repo.getByIDCalls != 0 {
		t.Fatal("repository lookup performed before agent authorization")
	}
}

func TestAgentCannotListUnscopedTickets(t *testing.T) {
	repo := &ticketRepositoryStub{}
	service := newTestService(repo)
	agent := domain.User{ID: "agent-1", Role: domain.RoleAgent}

	if _, err := service.ListForActor(context.Background(), agent, 20, 0); !errors.Is(err, ErrForbidden) {
		t.Fatalf("ListForActor() error = %v, want ErrForbidden", err)
	}
	if repo.listAllCalled {
		t.Fatal("agent request used unscoped ListAll")
	}
}

func TestAgentCannotTransitionTicketStatus(t *testing.T) {
	repo := &ticketRepositoryStub{tickets: map[domain.ID]domain.Ticket{
		"ticket-1": {ID: "ticket-1", CustomerID: "customer-1", Status: domain.TicketStatusOpen},
	}}
	service := newTestService(repo)
	agent := domain.User{ID: "agent-1", Role: domain.RoleAgent}

	if _, err := service.TransitionStatus(context.Background(), agent, "ticket-1", domain.TicketStatusInProgress); !errors.Is(err, ErrForbidden) {
		t.Fatalf("TransitionStatus() error = %v, want ErrForbidden", err)
	}
	if repo.updated.ID != "" {
		t.Fatal("repository Update called for agent before assignment rules exist")
	}
}

func TestInvalidActorCannotAccessTickets(t *testing.T) {
	repo := &ticketRepositoryStub{}
	service := newTestService(repo)

	if _, err := service.ListForActor(context.Background(), domain.User{ID: "unknown", Role: "owner"}, 10, 0); !errors.Is(err, ErrInvalidActor) {
		t.Fatalf("ListForActor() error = %v, want ErrInvalidActor", err)
	}
}
