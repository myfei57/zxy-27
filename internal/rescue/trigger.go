package rescue

import (
	"context"

	"github.com/google/uuid"
)

// Trigger starts a rescue: the case and its first notice are durable before
// the notification is pushed out.
func (s *Service) Trigger(ctx context.Context, elevatorID, reason string) (Rescue, error) {
	r := Rescue{
		ID:         uuid.NewString(),
		ElevatorID: elevatorID,
		Reason:     reason,
		Status:     StatusNotified,
		At:         now(),
	}
	if err := s.store.SaveRescue(ctx, r); err != nil {
		return Rescue{}, err
	}
	notice := Notice{
		ID:       uuid.NewString(),
		RescueID: r.ID,
		Channel:  "sms",
		At:       now(),
	}
	if err := s.store.AppendNotice(ctx, notice); err != nil {
		return Rescue{}, err
	}
	if err := s.notifier.Notify(ctx, notice); err != nil {
		return Rescue{}, err
	}
	return r, nil
}
