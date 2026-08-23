package console

import (
	"encoding/json"
	"net/http"

	"elevator/internal/elevator"
)

func renderJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func renderError(w http.ResponseWriter, status int, message string) {
	renderJSON(w, status, map[string]string{"error": message})
}

func decodeJSON(r *http.Request, into any) error {
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	return decoder.Decode(into)
}

type elevatorView struct {
	ID         string         `json:"id"`
	BuildingID string         `json:"building_id"`
	Name       string         `json:"name"`
	State      elevator.State `json:"state"`
	QuotaLimit int            `json:"quota_limit"`
	UpdatedAt  string         `json:"updated_at"`
}

func toElevatorView(el elevator.Elevator) elevatorView {
	return elevatorView{
		ID:         el.ID,
		BuildingID: el.BuildingID,
		Name:       el.Name,
		State:      el.State,
		QuotaLimit: el.QuotaLimit,
		UpdatedAt:  el.UpdatedAt,
	}
}
