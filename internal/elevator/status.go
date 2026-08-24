package elevator

import (
	"context"
	"fmt"
	"time"

	"elevator/internal/ride"

	"github.com/google/uuid"
)

// SetState changes the elevator state only after the corresponding ride
// record is durable, so a failed write never leaves a phantom state.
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
	el.UpdatedAt = now()
	return s.store.SaveElevator(ctx, el)
}
