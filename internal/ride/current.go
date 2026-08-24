package ride

import "context"

// Current returns the total travelled distance of one elevator by reading the
// live ride log instead of any cached snapshot.
func (s *Service) Current(ctx context.Context, elevatorID string) (int, error) {
	records, err := s.store.Rides(ctx, elevatorID)
	if err != nil {
		return 0, err
	}
	total := 0
	for _, rec := range records {
		total += rec.Distance
	}
	return total, nil
}
