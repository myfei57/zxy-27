package part

import (
	"context"
	"errors"

	"github.com/google/uuid"
)

// Register installs a new component for an elevator.
func (s *Service) Register(ctx context.Context, in RegisterInput) (Part, error) {
	if in.ElevatorID == "" {
		return Part{}, errors.New("part: elevator is required")
	}
	if in.Name == "" {
		return Part{}, errors.New("part: name is required")
	}
	p := Part{
		ID:          uuid.NewString(),
		ElevatorID:  in.ElevatorID,
		Name:        in.Name,
		MaxLife:     in.MaxLife,
		InstalledAt: now(),
	}
	if err := s.store.SavePart(ctx, p); err != nil {
		return Part{}, err
	}
	return p, nil
}
