package verifycase

import (
	"context"
	"testing"

	"elevator/internal/rescue"
)

func TestRescueRetrySkipsConfirmed(t *testing.T) {
	store := newRescueMemoryStore()
	notifier := &notifierCounting{}
	svc := rescue.NewService(store, notifier)
	r, err := svc.Trigger(context.Background(), "e1", "轿厢困人")
	if err != nil {
		t.Fatalf("trigger: %v", err)
	}
	if err := svc.Confirm(context.Background(), r.ID, "物业值班室"); err != nil {
		t.Fatalf("confirm: %v", err)
	}
	if err := svc.Retry(context.Background(), r.ID); err != nil {
		t.Fatalf("retry: %v", err)
	}
	notices, err := store.Notices(context.Background(), r.ID)
	if err != nil {
		t.Fatalf("notices: %v", err)
	}
	if len(notices) != 1 {
		t.Fatalf("retry delivered %d notices for a confirmed rescue", len(notices))
	}
	if notifier.count != 1 {
		t.Fatalf("retry pushed %d notifications for a confirmed rescue", notifier.count)
	}
}
