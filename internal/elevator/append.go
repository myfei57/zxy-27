package elevator

import (
	"context"

	"github.com/google/uuid"
)

// AppendAlarm checks the quota before storing the alarm so that an
// exhausted quota rejects the write instead of leaking it to disk.
func (s *Service) AppendAlarm(ctx context.Context, id, code, message string) error {
	ok, err := s.quota.Check(ctx, id)
	if err != nil {
		return err
	}
	if !ok {
		return ErrQuotaExhausted
	}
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
	return s.quota.Allocate(ctx, id)
}

// Alarms returns the durable alarms of one elevator.
func (s *Service) Alarms(ctx context.Context, id string) ([]Alarm, error) {
	return s.store.Alarms(ctx, id)
}
