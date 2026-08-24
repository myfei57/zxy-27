package verifycase

import (
	"context"
	"errors"
	"testing"

	"elevator/internal/upkeep"
)

func TestMaintenanceAfterFileDurable(t *testing.T) {
	store := newUpkeepMemoryStore()
	svc := upkeep.NewService(store, rideNoopLister{})
	report, err := svc.StartReport(context.Background(), "e1", "月度维保报告", "2026-08")
	if err != nil {
		t.Fatalf("start report: %v", err)
	}
	store.fileErr = errors.New("disk full")
	if err := svc.Build(context.Background(), report.ID); err == nil {
		t.Fatal("expected the report file write to fail")
	}
	got, err := svc.GetReport(context.Background(), report.ID)
	if err != nil {
		t.Fatalf("get report: %v", err)
	}
	if got.Status != upkeep.ReportPending {
		t.Fatalf("report marked %q although the file never landed", got.Status)
	}
}
