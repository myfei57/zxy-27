package rescue

import "context"

// List returns every rescue case.
func (s *Service) List(ctx context.Context) ([]Rescue, error) {
	return s.store.Rescues(ctx)
}

// Notices returns the durable notices of one rescue case.
func (s *Service) Notices(ctx context.Context, rescueID string) ([]Notice, error) {
	return s.store.Notices(ctx, rescueID)
}

// Get returns one rescue case by id.
func (s *Service) Get(ctx context.Context, rescueID string) (Rescue, error) {
	return s.store.Rescue(ctx, rescueID)
}
