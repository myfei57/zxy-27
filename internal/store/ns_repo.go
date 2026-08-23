package store

import (
	"context"

	"elevator/internal/ns"
)

// NsRepo persists communities and buildings as files.
type NsRepo struct {
	db *FileStore
}

// SaveCommunity atomically replaces the community document.
func (r *NsRepo) SaveCommunity(ctx context.Context, community ns.Community) error {
	return r.db.Overwrite("communities/"+community.ID, community)
}

// Communities lists every community.
func (r *NsRepo) Communities(ctx context.Context) ([]ns.Community, error) {
	names, err := r.db.Names("communities")
	if err != nil {
		return nil, err
	}
	communities := make([]ns.Community, 0, len(names))
	for _, id := range names {
		var community ns.Community
		if err := r.db.Read("communities/"+id, &community); err != nil {
			return nil, err
		}
		communities = append(communities, community)
	}
	return communities, nil
}

// Community reads one community document.
func (r *NsRepo) Community(ctx context.Context, id string) (ns.Community, error) {
	var community ns.Community
	if err := r.db.Read("communities/"+id, &community); err != nil {
		return ns.Community{}, err
	}
	return community, nil
}

// SaveBuilding atomically replaces the building document.
func (r *NsRepo) SaveBuilding(ctx context.Context, building ns.Building) error {
	return r.db.Overwrite("buildings/"+building.ID, building)
}

// Buildings lists the buildings of one community.
func (r *NsRepo) Buildings(ctx context.Context, communityID string) ([]ns.Building, error) {
	names, err := r.db.Names("buildings")
	if err != nil {
		return nil, err
	}
	buildings := make([]ns.Building, 0, len(names))
	for _, id := range names {
		var building ns.Building
		if err := r.db.Read("buildings/"+id, &building); err != nil {
			return nil, err
		}
		if building.CommunityID == communityID {
			buildings = append(buildings, building)
		}
	}
	return buildings, nil
}
