package store

import (
	"context"
	"encoding/json"

	"elevator/internal/rescue"
)

// RescueRepo persists rescue cases, notices and confirmations as files.
type RescueRepo struct {
	db *FileStore
}

// SaveRescue atomically replaces the rescue case document.
func (r *RescueRepo) SaveRescue(ctx context.Context, rescueCase rescue.Rescue) error {
	return r.db.Overwrite("rescues/"+rescueCase.ID, rescueCase)
}

// Rescue reads one rescue case document.
func (r *RescueRepo) Rescue(ctx context.Context, id string) (rescue.Rescue, error) {
	var rescueCase rescue.Rescue
	if err := r.db.Read("rescues/"+id, &rescueCase); err != nil {
		return rescue.Rescue{}, err
	}
	return rescueCase, nil
}

// Rescues lists every rescue case.
func (r *RescueRepo) Rescues(ctx context.Context) ([]rescue.Rescue, error) {
	names, err := r.db.Names("rescues")
	if err != nil {
		return nil, err
	}
	rescues := make([]rescue.Rescue, 0, len(names))
	for _, id := range names {
		rescueCase, err := r.Rescue(ctx, id)
		if err != nil {
			return nil, err
		}
		rescues = append(rescues, rescueCase)
	}
	return rescues, nil
}

// AppendNotice appends one durable notice line for the rescue.
func (r *RescueRepo) AppendNotice(ctx context.Context, notice rescue.Notice) error {
	return r.db.Append("notices/"+notice.RescueID, notice)
}

// Notices lists the durable notices of one rescue.
func (r *RescueRepo) Notices(ctx context.Context, rescueID string) ([]rescue.Notice, error) {
	lines, err := r.db.ReadLines("notices/" + rescueID)
	if err != nil {
		return nil, err
	}
	notices := make([]rescue.Notice, 0, len(lines))
	for _, line := range lines {
		var notice rescue.Notice
		if err := json.Unmarshal(line, &notice); err != nil {
			return nil, err
		}
		notices = append(notices, notice)
	}
	return notices, nil
}

// AppendConfirmation appends one durable confirmation line for the rescue.
func (r *RescueRepo) AppendConfirmation(ctx context.Context, confirmation rescue.Confirmation) error {
	return r.db.Append("confirmations/"+confirmation.RescueID, confirmation)
}

// Confirmations lists the durable confirmations of one rescue.
func (r *RescueRepo) Confirmations(ctx context.Context, rescueID string) ([]rescue.Confirmation, error) {
	lines, err := r.db.ReadLines("confirmations/" + rescueID)
	if err != nil {
		return nil, err
	}
	confirmations := make([]rescue.Confirmation, 0, len(lines))
	for _, line := range lines {
		var confirmation rescue.Confirmation
		if err := json.Unmarshal(line, &confirmation); err != nil {
			return nil, err
		}
		confirmations = append(confirmations, confirmation)
	}
	return confirmations, nil
}
