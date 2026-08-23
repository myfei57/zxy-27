package ns

import (
	"context"
	"errors"

	"github.com/google/uuid"
)

// Building is one building inside a community.
type Building struct {
	ID          string `json:"id"`
	CommunityID string `json:"community_id"`
	Name        string `json:"name"`
	Address     string `json:"address"`
}

// RegisterBuilding creates a building under a community.
func (s *Service) RegisterBuilding(ctx context.Context, communityID, name, address string) (Building, error) {
	if communityID == "" {
		return Building{}, errors.New("ns: community is required")
	}
	building := Building{
		ID:          uuid.NewString(),
		CommunityID: communityID,
		Name:        name,
		Address:     address,
	}
	if err := s.store.SaveBuilding(ctx, building); err != nil {
		return Building{}, err
	}
	return building, nil
}

// ListBuildings returns the buildings of one community.
func (s *Service) ListBuildings(ctx context.Context, communityID string) ([]Building, error) {
	return s.store.Buildings(ctx, communityID)
}
