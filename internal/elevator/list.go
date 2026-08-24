package elevator

import "context"

// List returns every registered elevator.
func (s *Service) List(ctx context.Context) ([]Elevator, error) {
	return s.store.Elevators(ctx)
}
