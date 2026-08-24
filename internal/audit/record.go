package audit

import (
	"context"
	"fmt"

	"elevator/internal/ride"

	"github.com/google/uuid"
)

// RecordRideSuccess writes the audit event only after the ride record has
// been persisted by the ride service.
func (s *Service) RecordRideSuccess(ctx context.Context, rec ride.Record) error {
	event := Event{
		ID:         uuid.NewString(),
		Kind:       "ride.success",
		ElevatorID: rec.ElevatorID,
		Detail:     fmt.Sprintf("ride %s recorded at seq %d", rec.ID, rec.Seq),
		At:         now(),
	}
	return s.store.AppendAudit(ctx, event)
}

// Record appends an arbitrary audit event.
func (s *Service) Record(ctx context.Context, event Event) error {
	if event.ID == "" {
		event.ID = uuid.NewString()
	}
	if event.At == "" {
		event.At = now()
	}
	return s.store.AppendAudit(ctx, event)
}
