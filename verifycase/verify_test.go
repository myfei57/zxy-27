package verifycase

import (
	"context"
	"errors"
	"testing"

	"elevator/internal/upkeep"
)

func TestInspectionWindowAfterSummaryDurable(t *testing.T) {
	store := newUpkeepMemoryStore()
	svc := upkeep.NewService(store, rideNoopLister{})
	window, err := svc.OpenWindow(context.Background(), "e1", "2026-W34")
	if err != nil {
		t.Fatalf("open window: %v", err)
	}
	store.summaryErr = errors.New("summary write failed")
	if err := svc.CloseWindow(context.Background(), window.ID); err == nil {
		t.Fatal("expected the summary write to fail")
	}
	got, err := store.Window(context.Background(), window.ID)
	if err != nil {
		t.Fatalf("window: %v", err)
	}
	if got.Closed {
		t.Fatal("window closed although its summary never landed")
	}
}
