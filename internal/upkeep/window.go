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

// CloseWindow persists the weekly summary first and only then marks the
// window closed, so a closed window always has a summary on disk.
func (s *Service) CloseWindow(ctx context.Context, windowID string) error {
	window, err := s.store.Window(ctx, windowID)
	if err != nil {
		return err
	}
	if window.Closed {
		return nil
	}
	summary, err := s.buildSummary(ctx, window)
	if err != nil {
		return err
	}
	if err := s.store.SaveSummary(ctx, summary); err != nil {
		return err
	}
	window.Closed = true
	window.SummaryID = summary.ID
	return s.store.SaveWindow(ctx, window)
}
