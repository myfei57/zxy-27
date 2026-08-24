package rescue

import (
	"context"

	"github.com/google/uuid"
)

// Retry re-delivers the rescue notice on every retry.
func (s *Service) Retry(ctx context.Context, rescueID string) error {
	if _, err := s.store.Rescue(ctx, rescueID); err != nil {
		return err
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
