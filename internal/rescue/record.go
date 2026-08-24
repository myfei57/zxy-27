package rescue

import "context"

// hasConfirmation reports whether the rescue already has a durable
// confirmation record.
func (s *Service) hasConfirmation(ctx context.Context, rescueID string) (bool, error) {
	confirmations, err := s.store.Confirmations(ctx, rescueID)
	if err != nil {
		return false, err
	}
	return len(confirmations) > 0, nil
}
