package verifycase

import (
	"context"
	"errors"
	"testing"

	"elevator/internal/ride"
)

func TestRideCursorAfterAckDurable(t *testing.T) {
	store := &rideMemoryStore{ackErr: errors.New("ack write failed")}
	svc := ride.NewService(store, auditNoop{})
	if err := svc.ReportSegment(context.Background(), "e1", 1, 8); err == nil {
		t.Fatal("expected the ack write to fail")
	}
	cursor, err := svc.GatewayCursor(context.Background())
	if err != nil {
		t.Fatalf("gateway cursor: %v", err)
	}
	if cursor != 0 {
		t.Fatalf("gateway cursor advanced to %d although the ack never landed", cursor)
	}
}
