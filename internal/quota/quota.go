package quota

import "time"

// Quota tracks how many alarm slots of one elevator are still available.
type Quota struct {
	ElevatorID string `json:"elevator_id"`
	Limit      int    `json:"limit"`
	Used       int    `json:"used"`
	UpdatedAt  string `json:"updated_at"`
}

func now() string {
	return time.Now().Format(time.RFC3339)
}
