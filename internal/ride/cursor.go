package ride

import "context"

// Cursor returns how many ride records have been durably delivered.
func (s *Service) Cursor(ctx context.Context) (int, error) {
	return s.store.LoadCursor(ctx)
}

// advanceCursor persists the next cursor value. It must be called only after
// the record it accounts for has been durably persisted, otherwise a failed
// write would advance the cursor and silently skip that seq.
func (s *Service) advanceCursor(ctx context.Context, current int) error {
	return s.store.SaveCursor(ctx, current+1)
}
