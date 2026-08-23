package elevator

import (
	"context"
	"errors"

	"github.com/google/uuid"
)

// Register creates a running elevator under a building.
func (s *Service) Register(ctx context.Context, in RegisterInput) (Elevator, error) {
	if in.BuildingID == "" {
		return Elevator{}, errors.New("elevator: building is required")
	}
	if in.Name == "" {
		return Elevator{}, errors.New("elevator: name is required")
	}
	el := Elevator{
		ID:         uuid.NewString(),
		BuildingID: in.BuildingID,
		Name:       in.Name,
		State:      StateRunning,
		QuotaLimit: in.QuotaLimit,
		UpdatedAt:  now(),
	}
	if err := s.store.SaveElevator(ctx, el); err != nil {
		return Elevator{}, err
	}
	return el, nil
}
