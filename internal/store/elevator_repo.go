package store

import (
	"context"
	"encoding/json"

	"elevator/internal/elevator"
)

// ElevatorRepo persists elevators and alarms as files.
type ElevatorRepo struct {
	db *FileStore
}

// SaveElevator atomically replaces the elevator document.
func (r *ElevatorRepo) SaveElevator(ctx context.Context, el elevator.Elevator) error {
	return r.db.Overwrite("elevators/"+el.ID, el)
}

// Elevator reads one elevator document.
func (r *ElevatorRepo) Elevator(ctx context.Context, id string) (elevator.Elevator, error) {
	var el elevator.Elevator
	if err := r.db.Read("elevators/"+id, &el); err != nil {
		return elevator.Elevator{}, err
	}
	return el, nil
}

// Elevators lists every registered elevator.
func (r *ElevatorRepo) Elevators(ctx context.Context) ([]elevator.Elevator, error) {
	names, err := r.db.Names("elevators")
	if err != nil {
		return nil, err
	}
	elevators := make([]elevator.Elevator, 0, len(names))
	for _, id := range names {
		el, err := r.Elevator(ctx, id)
		if err != nil {
			return nil, err
		}
		elevators = append(elevators, el)
	}
	return elevators, nil
}

// AppendAlarm appends one durable alarm line for the elevator.
func (r *ElevatorRepo) AppendAlarm(ctx context.Context, alarm elevator.Alarm) error {
	return r.db.Append("alarms/"+alarm.ElevatorID, alarm)
}

// Alarms lists the durable alarms of one elevator.
func (r *ElevatorRepo) Alarms(ctx context.Context, elevatorID string) ([]elevator.Alarm, error) {
	lines, err := r.db.ReadLines("alarms/" + elevatorID)
	if err != nil {
		return nil, err
	}
	alarms := make([]elevator.Alarm, 0, len(lines))
	for _, line := range lines {
		var alarm elevator.Alarm
		if err := json.Unmarshal(line, &alarm); err != nil {
			return nil, err
		}
		alarms = append(alarms, alarm)
	}
	return alarms, nil
}
