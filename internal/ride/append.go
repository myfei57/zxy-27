package ride

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// Append records the audit success event before the ride record is persisted.
func (s *Service) Append(ctx context.Context, rec Record) error {
	if rec.ID == "" {
		rec.ID = uuid.NewString()
	}
	if rec.At == "" {
		rec.At = time.Now().Format(time.RFC3339)
	}
	if err := s.audit.RecordRideSuccess(ctx, rec); err != nil {
		return err
	}
	cur, err := s.store.LoadCursor(ctx)
	if err != nil {
		return err
	}
	rec.Seq = cur + 1
	if err := s.store.AppendRide(ctx, rec); err != nil {
		return err
	}
	return s.advanceCursor(ctx, cur)
}
