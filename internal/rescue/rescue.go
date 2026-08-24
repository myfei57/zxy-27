package rescue

import "time"

// Rescue is one trapped-person rescue case.
type Rescue struct {
	ID         string `json:"id"`
	ElevatorID string `json:"elevator_id"`
	Reason     string `json:"reason"`
	Status     string `json:"status"`
	At         string `json:"at"`
}

// Notice is one delivered rescue notification.
type Notice struct {
	ID       string `json:"id"`
	RescueID string `json:"rescue_id"`
	Channel  string `json:"channel"`
	At       string `json:"at"`
}

// Confirmation records that a rescue was acknowledged.
type Confirmation struct {
	ID       string `json:"id"`
	RescueID string `json:"rescue_id"`
	By       string `json:"by"`
	At       string `json:"at"`
}

const (
	StatusNotified  = "notified"
	StatusConfirmed = "confirmed"
)

func now() string {
	return time.Now().Format(time.RFC3339)
}
