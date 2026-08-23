package store

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"

	"elevator/internal/ride"
)

// RideRepo persists ride records, acks and cursors as files.
type RideRepo struct {
	db *FileStore
}

// AppendRide appends one durable ride record line.
func (r *RideRepo) AppendRide(ctx context.Context, rec ride.Record) error {
	return r.db.Append("rides", rec)
}

// Rides returns the ride records of one elevator.
func (r *RideRepo) Rides(ctx context.Context, elevatorID string) ([]ride.Record, error) {
	lines, err := r.db.ReadLines("rides")
	if err != nil {
		return nil, err
	}
	records := make([]ride.Record, 0, len(lines))
	for _, line := range lines {
		var rec ride.Record
		if err := json.Unmarshal(line, &rec); err != nil {
			return nil, err
		}
		if rec.ElevatorID == elevatorID {
			records = append(records, rec)
		}
	}
	return records, nil
}

// LoadCursor reads the durably delivered ride count.
func (r *RideRepo) LoadCursor(ctx context.Context) (int, error) {
	return r.loadCounter("ride-cursor")
}

// SaveCursor persists the delivered ride count.
func (r *RideRepo) SaveCursor(ctx context.Context, value int) error {
	return r.db.Overwrite("ride-cursor", value)
}

// AppendAck appends one durable gateway acknowledgment.
func (r *RideRepo) AppendAck(ctx context.Context, ack ride.Ack) error {
	return r.db.Append("acks", ack)
}

// LoadGatewayCursor reads the acknowledged report progress.
func (r *RideRepo) LoadGatewayCursor(ctx context.Context) (int, error) {
	return r.loadCounter("gateway-cursor")
}

// SaveGatewayCursor persists the acknowledged report progress.
func (r *RideRepo) SaveGatewayCursor(ctx context.Context, value int) error {
	return r.db.Overwrite("gateway-cursor", value)
}

func (r *RideRepo) loadCounter(kind string) (int, error) {
	var value int
	if err := r.db.Read(kind, &value); err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return 0, nil
		}
		return 0, err
	}
	return value, nil
}
