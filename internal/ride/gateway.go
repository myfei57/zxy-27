package ride

import (
	"context"
	"errors"
)

// ReportSegment acknowledges a reported ride segment only after the ack is
// durable, then advances the gateway report cursor to the acknowledged seq.
func (s *Service) ReportSegment(ctx context.Context, elevatorID string, from, to int) error {
	if to <= from {
		return errors.New("ride: segment range must be increasing")
	}
	ack := newAck(elevatorID, to)
	if err := s.recordAck(ctx, ack); err != nil {
		return err
	}
	return s.store.SaveGatewayCursor(ctx, to)
}

// GatewayCursor returns the highest durably acknowledged report segment.
func (s *Service) GatewayCursor(ctx context.Context) (int, error) {
	return s.store.LoadGatewayCursor(ctx)
}
