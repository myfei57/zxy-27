package verifycase

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"elevator/internal/elevator"
)

func TestElevatorQueryCurrentState(t *testing.T) {
	stack := newConsoleStack(t)
	el, err := stack.elevators.Register(context.Background(), elevator.RegisterInput{BuildingID: "b1", Name: "东梯", QuotaLimit: 10})
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	if status, _ := getJSON(stack.handler, "/api/elevators"); status != http.StatusOK {
		t.Fatalf("first list status %d", status)
	}
	if err := stack.elevators.SetState(context.Background(), el.ID, elevator.StateFault); err != nil {
		t.Fatalf("set state: %v", err)
	}
	status, body := getJSON(stack.handler, "/api/elevators")
	if status != http.StatusOK {
		t.Fatalf("second list status %d", status)
	}
	if !strings.Contains(body, "fault") {
		t.Fatalf("console served a stale elevator snapshot: %s", body)
	}
}
