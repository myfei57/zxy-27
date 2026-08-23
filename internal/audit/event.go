package audit

import "time"

// Event is one durable audit line describing a platform action.
type Event struct {
	ID         string `json:"id"`
	Kind       string `json:"kind"`
	ElevatorID string `json:"elevator_id,omitempty"`
	Detail     string `json:"detail"`
	At         string `json:"at"`
}

func now() string {
	return time.Now().Format(time.RFC3339)
}
