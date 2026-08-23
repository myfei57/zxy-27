package quota

import "context"

// Store is the persistence contract for elevator quotas.
type Store interface {
	LoadQuota(ctx context.Context, elevatorID string) (Quota, error)
	SaveQuota(ctx context.Context, quota Quota) error
}

// Service manages alarm quota gates and accounting.
type Service struct {
	store Store
}

// NewService wires the quota service to its persistence.
func NewService(store Store) *Service {
	return &Service{store: store}
}
