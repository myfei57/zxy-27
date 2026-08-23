package ride

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// Append persists one ride record and advances the delivery cursor.
func (s *Service) Append(ctx context.Context, rec Record) error {
	if rec.ID == "" {
		rec.ID = uuid.NewString()
	}
	if rec.At == "" {
		rec.At = time.Now().Format(time.RFC3339)
	}
	cur, err := s.store.LoadCursor(ctx)
	if err != nil {
		return err
	}
	rec.Seq = cur + 1
	if err := s.advanceCursor(ctx, cur); err != nil {
		return err
	}
	if err := s.store.AppendRide(ctx, rec); err != nil {
		return err
	}
	return s.audit.RecordRideSuccess(ctx, rec)
}
