package upkeep

import (
	"context"

	"github.com/google/uuid"
)

// Plan is the recurring maintenance plan of one elevator.
type Plan struct {
	ID           string `json:"id"`
	ElevatorID   string `json:"elevator_id"`
	IntervalDays int    `json:"interval_days"`
	LastAt       string `json:"last_at"`
}

// CreatePlan registers a recurring maintenance plan.
func (s *Service) CreatePlan(ctx context.Context, elevatorID string, intervalDays int) (Plan, error) {
	plan := Plan{
		ID:           uuid.NewString(),
		ElevatorID:   elevatorID,
		IntervalDays: intervalDays,
		LastAt:       now(),
	}
	if err := s.store.SavePlan(ctx, plan); err != nil {
		return Plan{}, err
	}
	return plan, nil
}

// ListPlans returns every maintenance plan.
func (s *Service) ListPlans(ctx context.Context) ([]Plan, error) {
	return s.store.Plans(ctx)
}
