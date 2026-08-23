package store

import (
	"context"

	"elevator/internal/part"
)

// PartRepo persists elevator parts as files.
type PartRepo struct {
	db *FileStore
}

// SavePart atomically replaces the part document.
func (r *PartRepo) SavePart(ctx context.Context, p part.Part) error {
	return r.db.Overwrite("parts/"+p.ID, p)
}

// Part reads one part document.
func (r *PartRepo) Part(ctx context.Context, id string) (part.Part, error) {
	var p part.Part
	if err := r.db.Read("parts/"+id, &p); err != nil {
		return part.Part{}, err
	}
	return p, nil
}

// Parts lists every tracked component.
func (r *PartRepo) Parts(ctx context.Context) ([]part.Part, error) {
	names, err := r.db.Names("parts")
	if err != nil {
		return nil, err
	}
	parts := make([]part.Part, 0, len(names))
	for _, id := range names {
		p, err := r.Part(ctx, id)
		if err != nil {
			return nil, err
		}
		parts = append(parts, p)
	}
	return parts, nil
}
