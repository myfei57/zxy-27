package quota

import "context"

// Init creates the quota record of a newly registered elevator.
func (s *Service) Init(ctx context.Context, elevatorID string, limit int) error {
	q := Quota{
		ElevatorID: elevatorID,
		Limit:      limit,
		UpdatedAt:  now(),
	}
	return s.store.SaveQuota(ctx, q)
}

// Allocate consumes one alarm slot after an alarm has been durably written.
func (s *Service) Allocate(ctx context.Context, elevatorID string) error {
	q, err := s.store.LoadQuota(ctx, elevatorID)
	if err != nil {
		return err
	}
	q.Used++
	q.UpdatedAt = now()
	return s.store.SaveQuota(ctx, q)
}

// Usage returns the number of alarm slots already used by one elevator.
func (s *Service) Usage(ctx context.Context, elevatorID string) (int, error) {
	q, err := s.store.LoadQuota(ctx, elevatorID)
	if err != nil {
		return 0, err
	}
	return q.Used, nil
}
