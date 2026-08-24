package elevator

import (
	"context"

	"github.com/google/uuid"
)

// AppendAlarm stores the alarm first and checks the quota afterwards.
func (s *Service) AppendAlarm(ctx context.Context, id, code, message string) error {
	alarm := Alarm{
		ID:         uuid.NewString(),
		ElevatorID: id,
		Code:       code,
		Message:    message,
		At:         now(),
	}
	if err := s.store.AppendAlarm(ctx, alarm); err != nil {
		return err
	}
	ok, err := s.quota.Check(ctx, id)
	if err != nil {
		return err
	}
	if !ok {
		return ErrQuotaExhausted
	}
	return s.quota.Allocate(ctx, id)
}

// Alarms returns the durable alarms of one elevator.
func (s *Service) Alarms(ctx context.Context, id string) ([]Alarm, error) {
	return s.store.Alarms(ctx, id)
}
