package ns

import (
	"context"

	"github.com/google/uuid"
)

// Community is one residential complex.
type Community struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	At   string `json:"at"`
}

// RegisterCommunity creates a new community.
func (s *Service) RegisterCommunity(ctx context.Context, name string) (Community, error) {
	community := Community{ID: uuid.NewString(), Name: name, At: now()}
	if err := s.store.SaveCommunity(ctx, community); err != nil {
		return Community{}, err
	}
	return community, nil
}

// ListCommunities returns all communities.
func (s *Service) ListCommunities(ctx context.Context) ([]Community, error) {
	return s.store.Communities(ctx)
}

// GetCommunity returns one community by id.
func (s *Service) GetCommunity(ctx context.Context, id string) (Community, error) {
	return s.store.Community(ctx, id)
}
