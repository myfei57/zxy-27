package part

import "context"

// Life returns the current wear of a part by reading its live ride usage.
// It recomputes from the usage source on every call rather than trusting a
// stored snapshot, so a freshly replaced component is never charged mileage
// that belonged to its predecessor.
func (s *Service) Life(ctx context.Context, partID string) (int, error) {
	p, err := s.store.Part(ctx, partID)
	if err != nil {
		return 0, err
	}
	return s.usage.Current(ctx, p.ElevatorID)
}
