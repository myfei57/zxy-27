package rescue

import (
	"context"

	"github.com/google/uuid"
)

// Retry re-delivers the rescue notice only when no confirmation has been
// recorded yet, so an already-handled rescue is never notified twice.
func (s *Service) Retry(ctx context.Context, rescueID string) error {
	if _, err := s.store.Rescue(ctx, rescueID); err != nil {
		return err
	}
	confirmed, err := s.hasConfirmation(ctx, rescueID)
	if err != nil {
		return err
	}
	if confirmed {
		return nil
	}
	notice := Notice{
		ID:       uuid.NewString(),
		RescueID: rescueID,
		Channel:  "sms",
		At:       now(),
	}
	if err := s.store.AppendNotice(ctx, notice); err != nil {
		return err
	}
	return s.notifier.Notify(ctx, notice)
}
