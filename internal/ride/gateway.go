package ride

import (
	"context"
	"errors"
)

// ReportSegment advances the gateway cursor before the ack is persisted.
func (s *Service) ReportSegment(ctx context.Context, elevatorID string, from, to int) error {
	if to <= from {
		return errors.New("ride: segment range must be increasing")
	}
	ack := newAck(elevatorID, to)
	if err := s.store.SaveGatewayCursor(ctx, to); err != nil {
		return err
	}
	return s.recordAck(ctx, ack)
}

// GatewayCursor returns the highest durably acknowledged report segment.
func (s *Service) GatewayCursor(ctx context.Context) (int, error) {
	return s.store.LoadGatewayCursor(ctx)
}
