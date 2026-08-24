package elevator

import (
	"context"

	"elevator/internal/ride"
)

// ElevatorStore is the persistence contract for elevators and their alarms.
type ElevatorStore interface {
	SaveElevator(ctx context.Context, elevator Elevator) error
	Elevator(ctx context.Context, id string) (Elevator, error)
	Elevators(ctx context.Context) ([]Elevator, error)
	AppendAlarm(ctx context.Context, alarm Alarm) error
	Alarms(ctx context.Context, elevatorID string) ([]Alarm, error)
}

// RideRecorder lets the elevator service persist a ride record before any
// state change becomes visible.
type RideRecorder interface {
	Append(ctx context.Context, rec ride.Record) error
}

// QuotaChecker gates alarm writes against the elevator quota.
type QuotaChecker interface {
	Check(ctx context.Context, elevatorID string) (bool, error)
	Allocate(ctx context.Context, elevatorID string) error
}

// Service manages elevator registration, state and alarms.
type Service struct {
	store ElevatorStore
	rides RideRecorder
	quota QuotaChecker
}

// NewService wires the elevator service to its persistence and peers.
func NewService(store ElevatorStore, rides RideRecorder, quota QuotaChecker) *Service {
	return &Service{store: store, rides: rides, quota: quota}
}
