package elevator

import (
	"errors"
	"time"
)

// State is the lifecycle state machine of one elevator.
type State string

const (
	StateRunning     State = "running"
	StateFault       State = "fault"
	StateMaintenance State = "maintenance"
	StateNormal      State = "normal"
)

// Elevator is one registered elevator machine.
type Elevator struct {
	ID         string `json:"id"`
	BuildingID string `json:"building_id"`
	Name       string `json:"name"`
	State      State  `json:"state"`
	QuotaLimit int    `json:"quota_limit"`
	UpdatedAt  string `json:"updated_at"`
}

// Alarm is one durable alarm event for an elevator.
type Alarm struct {
	ID         string `json:"id"`
	ElevatorID string `json:"elevator_id"`
	Code       string `json:"code"`
	Message    string `json:"message"`
	At         string `json:"at"`
}

// RegisterInput describes a new elevator.
type RegisterInput struct {
	BuildingID string
	Name       string
	QuotaLimit int
}

// ErrQuotaExhausted reports that the elevator alarm quota is full.
var ErrQuotaExhausted = errors.New("elevator: alarm quota exhausted")

func now() string {
	return time.Now().Format(time.RFC3339)
}
