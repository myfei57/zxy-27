package verifycase

import (
	"context"
	"errors"
	"testing"

	"elevator/internal/elevator"
)

func TestElevatorStateAfterRecordDurable(t *testing.T) {
	svc := elevator.NewService(newElevatorMemoryStore(), failingRideRecorder{err: errors.New("disk full")}, quotaAlwaysOK{})
	el, err := svc.Register(context.Background(), elevator.RegisterInput{BuildingID: "b1", Name: "东梯", QuotaLimit: 10})
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	if err := svc.SetState(context.Background(), el.ID, elevator.StateMaintenance); err == nil {
		t.Fatal("expected the ride record write to fail")
	}
	got, err := svc.Current(context.Background(), el.ID)
	if err != nil {
		t.Fatalf("current: %v", err)
	}
	if got.State != elevator.StateRunning {
		t.Fatalf("state flipped to %q although the ride record never landed", got.State)
	}
}
