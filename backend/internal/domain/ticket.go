package domain

type TicketStatus string

const (
	TicketStatusOpen       TicketStatus = "open"
	TicketStatusInProgress TicketStatus = "in_progress"
	TicketStatusResolved   TicketStatus = "resolved"
	TicketStatusClosed     TicketStatus = "closed"
)

func (s TicketStatus) IsValid() bool {
	switch s {
	case TicketStatusOpen, TicketStatusInProgress, TicketStatusResolved, TicketStatusClosed:
		return true
	default:
		return false
	}
}

// CanTransitionTo centralizes the initial ticket lifecycle.
// Reopening is intentionally excluded until its authorization and product rules are confirmed.
func (s TicketStatus) CanTransitionTo(next TicketStatus) bool {
	switch s {
	case TicketStatusOpen:
		return next == TicketStatusInProgress
	case TicketStatusInProgress:
		return next == TicketStatusResolved
	case TicketStatusResolved:
		return next == TicketStatusClosed
	default:
		return false
	}
}

type Ticket struct {
	ID          ID
	CustomerID  ID
	Subject     string
	Description string
	Status      TicketStatus
}
