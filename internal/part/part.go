package part

import "time"

// Part is one tracked elevator component with a wear budget.
type Part struct {
	ID          string `json:"id"`
	ElevatorID  string `json:"elevator_id"`
	Name        string `json:"name"`
	MaxLife     int    `json:"max_life"`
	Life        int    `json:"life"`
	InstalledAt string `json:"installed_at"`
}

// RegisterInput describes a newly installed component.
type RegisterInput struct {
	ElevatorID string
	Name       string
	MaxLife    int
}

func now() string {
	return time.Now().Format(time.RFC3339)
}
