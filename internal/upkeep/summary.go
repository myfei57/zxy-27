package upkeep

import (
	"context"

	"github.com/google/uuid"
)

// Summary is the durable weekly aggregation of one inspection window.
type Summary struct {
	ID         string `json:"id"`
	WindowID   string `json:"window_id"`
	ElevatorID string `json:"elevator_id"`
	Rides      int    `json:"rides"`
	Faults     int    `json:"faults"`
	At         string `json:"at"`
}

// buildSummary aggregates the live ride records of the window's elevator.
func (s *Service) buildSummary(ctx context.Context, window Window) (Summary, error) {
	records, err := s.rides.ListRides(ctx, window.ElevatorID)
	if err != nil {
		return Summary{}, err
	}
	faults := 0
	for _, rec := range records {
		if rec.Kind == "fault" {
			faults++
		}
	}
	return Summary{
		ID:         uuid.NewString(),
		WindowID:   window.ID,
		ElevatorID: window.ElevatorID,
		Rides:      len(records),
		Faults:     faults,
		At:         now(),
	}, nil
}

// Summaries returns every persisted window summary.
func (s *Service) Summaries(ctx context.Context) ([]Summary, error) {
	return s.store.Summaries(ctx)
}
