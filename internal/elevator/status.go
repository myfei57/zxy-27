package elevator

import (
	"context"
	"fmt"
	"time"

	"elevator/internal/ride"

	"github.com/google/uuid"
)

// SetState applies a new lifecycle state to the elevator.
//
// The fault ride record must land on disk before the elevator state is
// allowed to flip: if the ride log write fails, the state stays untouched so a
// crash can never leave a state change without a matching ride entry for the
// maintenance crew to trace back to.
func (s *Service) SetState(ctx context.Context, id string, state State) error {
	el, err := s.store.Elevator(ctx, id)
	if err != nil {
		return err
	}
	if !s.transitionAllowed(el.State, state) {
		return fmt.Errorf("elevator: invalid transition %s -> %s", el.State, state)
	}
	rec := ride.Record{
		ID:         uuid.NewString(),
		ElevatorID: id,
		Kind:       "state",
		Direction:  "state-change",
		At:         time.Now().Format(time.RFC3339),
	}
	if err := s.rides.Append(ctx, rec); err != nil {
		return err
	}
	el.State = state
	el.UpdatedAt = time.Now().Format(time.RFC3339)
	return s.store.SaveElevator(ctx, el)
}
