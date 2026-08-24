package verifycase

import (
	"context"
	"errors"
	"testing"

	"elevator/internal/ride"
)

func TestRideCursorAfterRecordDurable(t *testing.T) {
	store := &rideMemoryStore{appendErr: errors.New("disk full")}
	svc := ride.NewService(store, auditNoop{})
	if err := svc.Append(context.Background(), ride.Record{ElevatorID: "e1", Kind: "normal", Distance: 120}); err == nil {
		t.Fatal("expected the ride write to fail")
	}
	cursor, err := svc.Cursor(context.Background())
	if err != nil {
		t.Fatalf("cursor: %v", err)
	}
	if cursor != 0 {
		t.Fatalf("cursor advanced to %d although the record never landed", cursor)
	}
}
