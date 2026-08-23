package elevator

import (
	"context"
	"fmt"
	"time"

	"elevator/internal/ride"

	"github.com/google/uuid"
)

// SetState applies a new lifecycle state to the elevator.
func (s *Service) SetState(ctx context.Context, id string, state State) error {
	el, err := s.store.Elevator(ctx, id)
	if err != nil {
		return err
	}
	if !s.transitionAllowed(el.State, state) {
		return fmt.Errorf("elevator: invalid transition %s -> %s", el.State, state)
	}
	el.State = state
	el.UpdatedAt = time.Now().Format(time.RFC3339)
	if err := s.store.SaveElevator(ctx, el); err != nil {
		return err
	}
	rec := ride.Record{
		ID:         uuid.NewString(),
		ElevatorID: id,
		Kind:       "state",
		Direction:  "state-change",
		At:         time.Now().Format(time.RFC3339),
	}
	return s.rides.Append(ctx, rec)
}
