package ns

import (
	"context"
	"time"
)

// Store is the persistence contract for communities and buildings.
type Store interface {
	SaveCommunity(ctx context.Context, community Community) error
	Community(ctx context.Context, id string) (Community, error)
	Communities(ctx context.Context) ([]Community, error)
	SaveBuilding(ctx context.Context, building Building) error
	Buildings(ctx context.Context, communityID string) ([]Building, error)
}

// Service manages community and building namespaces.
type Service struct {
	store Store
}

// NewService wires the namespace service to its persistence.
func NewService(store Store) *Service {
	return &Service{store: store}
}

func now() string {
	return time.Now().Format(time.RFC3339)
}
