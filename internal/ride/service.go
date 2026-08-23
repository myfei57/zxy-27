package ride

import "context"

// ListRides returns every ride record of one elevator.
func (s *Service) ListRides(ctx context.Context, elevatorID string) ([]Record, error) {
	return s.store.Rides(ctx, elevatorID)
}
