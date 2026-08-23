package store

import (
	"context"
	"errors"
	"io/fs"

	"elevator/internal/quota"
)

// QuotaRepo persists elevator alarm quotas as files.
type QuotaRepo struct {
	db *FileStore
}

// LoadQuota reads one quota document; a missing quota behaves as exhausted.
func (r *QuotaRepo) LoadQuota(ctx context.Context, elevatorID string) (quota.Quota, error) {
	var q quota.Quota
	if err := r.db.Read("quotas/"+elevatorID, &q); err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return quota.Quota{ElevatorID: elevatorID}, nil
		}
		return quota.Quota{}, err
	}
	return q, nil
}

// SaveQuota atomically replaces the quota document.
func (r *QuotaRepo) SaveQuota(ctx context.Context, q quota.Quota) error {
	return r.db.Overwrite("quotas/"+q.ElevatorID, q)
}
