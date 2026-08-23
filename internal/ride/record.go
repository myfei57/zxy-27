package ride

import "time"

// Record is one ride event reported by an elevator gateway and appended to
// the durable ride log.
type Record struct {
	ID         string `json:"id"`
	ElevatorID string `json:"elevator_id"`
	Kind       string `json:"kind"`
	Direction  string `json:"direction"`
	Distance   int    `json:"distance"`
	At         string `json:"at"`
	Seq        int    `json:"seq"`
}

// Ack is the durable gateway acknowledgment for one reported ride segment.
type Ack struct {
	ID         string `json:"id"`
	ElevatorID string `json:"elevator_id"`
	Seq        int    `json:"seq"`
	At         string `json:"at"`
}

func now() string {
	return time.Now().Format(time.RFC3339)
}
