package rescue

import (
	"context"

	"github.com/google/uuid"
)

// Confirm records a confirmation and moves the rescue to confirmed.
func (s *Service) Confirm(ctx context.Context, rescueID, by string) error {
	if _, err := s.store.Rescue(ctx, rescueID); err != nil {
		return err
	}
	confirmation := Confirmation{
		ID:       uuid.NewString(),
		RescueID: rescueID,
		By:       by,
		At:       now(),
	}
	if err := s.store.AppendConfirmation(ctx, confirmation); err != nil {
		return err
	}
	r, err := s.store.Rescue(ctx, rescueID)
	if err != nil {
		return err
	}
	r.Status = StatusConfirmed
	return s.store.SaveRescue(ctx, r)
}
