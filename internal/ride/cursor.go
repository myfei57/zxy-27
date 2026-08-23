package ride

import "context"

// Cursor returns how many ride records have been durably delivered.
func (s *Service) Cursor(ctx context.Context) (int, error) {
	return s.store.LoadCursor(ctx)
}

// advanceCursor persists the next cursor value after the record landed.
func (s *Service) advanceCursor(ctx context.Context, current int) error {
	return s.store.SaveCursor(ctx, current+1)
}
