package quota

import "context"

// Check reports whether the elevator still has free alarm slots.
func (s *Service) Check(ctx context.Context, elevatorID string) (bool, error) {
	q, err := s.store.LoadQuota(ctx, elevatorID)
	if err != nil {
		return false, err
	}
	return q.Used < q.Limit, nil
}
