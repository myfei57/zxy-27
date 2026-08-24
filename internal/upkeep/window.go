package upkeep

import (
	"context"

	"github.com/google/uuid"
)

// Window is one annual-inspection aggregation window.
type Window struct {
	ID         string `json:"id"`
	ElevatorID string `json:"elevator_id"`
	Week       string `json:"week"`
	Closed     bool   `json:"closed"`
	SummaryID  string `json:"summary_id,omitempty"`
}

// OpenWindow opens a fresh inspection window for a week.
func (s *Service) OpenWindow(ctx context.Context, elevatorID, week string) (Window, error) {
	window := Window{
		ID:         uuid.NewString(),
		ElevatorID: elevatorID,
		Week:       week,
		Closed:     false,
	}
	if err := s.store.SaveWindow(ctx, window); err != nil {
		return Window{}, err
	}
	return window, nil
}

// CloseWindow marks the window closed before its summary is persisted.
func (s *Service) CloseWindow(ctx context.Context, windowID string) error {
	window, err := s.store.Window(ctx, windowID)
	if err != nil {
		return err
	}
	if window.Closed {
		return nil
	}
	window.Closed = true
	if err := s.store.SaveWindow(ctx, window); err != nil {
		return err
	}
	summary, err := s.buildSummary(ctx, window)
	if err != nil {
		return err
	}
	return s.store.SaveSummary(ctx, summary)
}
