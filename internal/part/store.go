package part

import "context"

// Store is the persistence contract for elevator parts.
type Store interface {
	SavePart(ctx context.Context, p Part) error
	Part(ctx context.Context, id string) (Part, error)
	Parts(ctx context.Context) ([]Part, error)
}

// UsageSource reads the live ride usage of an elevator.
type UsageSource interface {
	Current(ctx context.Context, elevatorID string) (int, error)
}

// Service manages part registration and life statistics.
type Service struct {
	store Store
	usage UsageSource
}

// NewService wires the part service to its persistence and usage peer.
func NewService(store Store, usage UsageSource) *Service {
	return &Service{store: store, usage: usage}
}
