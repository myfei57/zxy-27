package audit

import "context"

// Store is the persistence contract for audit events.
type Store interface {
	AppendAudit(ctx context.Context, event Event) error
	Audits(ctx context.Context) ([]Event, error)
}

// Service appends and lists durable audit events.
type Service struct {
	store Store
}

// NewService wires the audit service to its persistence.
func NewService(store Store) *Service {
	return &Service{store: store}
}
