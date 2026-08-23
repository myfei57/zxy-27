package ride

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// newAck builds the acknowledgment for the highest seq of a reported segment.
func newAck(elevatorID string, seq int) Ack {
	return Ack{
		ID:         uuid.NewString(),
		ElevatorID: elevatorID,
		Seq:        seq,
		At:         time.Now().Format(time.RFC3339),
	}
}

// recordAck persists one gateway acknowledgment.
func (s *Service) recordAck(ctx context.Context, ack Ack) error {
	return s.store.AppendAck(ctx, ack)
}
