package verifycase

import (
	"context"
	"errors"
	"testing"

	"elevator/internal/elevator"
)

func TestElevatorQuotaRejectsBeforeWrite(t *testing.T) {
	store := newElevatorMemoryStore()
	svc := elevator.NewService(store, nil, &quotaFull{})
	if err := svc.AppendAlarm(context.Background(), "e1", "E110", "运行超速"); !errors.Is(err, elevator.ErrQuotaExhausted) {
		t.Fatalf("expected quota exhausted, got %v", err)
	}
	alarms, err := store.Alarms(context.Background(), "e1")
	if err != nil {
		t.Fatalf("alarms: %v", err)
	}
	if len(alarms) != 0 {
		t.Fatalf("%d alarms landed although the quota was full", len(alarms))
	}
}
