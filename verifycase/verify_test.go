package verifycase

import (
	"context"
	"errors"
	"testing"

	"elevator/internal/ride"
)

func TestAuditAfterRideDurable(t *testing.T) {
	store := &rideMemoryStore{appendErr: errors.New("disk full")}
	audits := &auditCounting{}
	svc := ride.NewService(store, audits)
	if err := svc.Append(context.Background(), ride.Record{ElevatorID: "e1", Kind: "normal"}); err == nil {
		t.Fatal("expected the ride write to fail")
	}
	if audits.count != 0 {
		t.Fatalf("audit recorded %d success events although the ride never landed", audits.count)
	}
}
