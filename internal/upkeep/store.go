package upkeep

import (
	"context"

	"elevator/internal/ride"
)

// Store is the persistence contract for reports, report files, inspection
// windows, summaries and maintenance plans.
type Store interface {
	SaveReportMeta(ctx context.Context, report Report) error
	ReportMeta(ctx context.Context, id string) (Report, error)
	Reports(ctx context.Context) ([]Report, error)
	SaveReportFile(ctx context.Context, id, content string) error
	ReportFile(ctx context.Context, id string) (string, error)
	SaveWindow(ctx context.Context, window Window) error
	Window(ctx context.Context, id string) (Window, error)
	Windows(ctx context.Context) ([]Window, error)
	SaveSummary(ctx context.Context, summary Summary) error
	Summaries(ctx context.Context) ([]Summary, error)
	SavePlan(ctx context.Context, plan Plan) error
	Plans(ctx context.Context) ([]Plan, error)
}

// RideLister feeds the upkeep reports with live ride records.
type RideLister interface {
	ListRides(ctx context.Context, elevatorID string) ([]ride.Record, error)
}

// Service manages maintenance plans, reports, files and inspection windows.
type Service struct {
	store Store
	rides RideLister
}

// NewService wires the upkeep service to its persistence and ride peer.
func NewService(store Store, rides RideLister) *Service {
	return &Service{store: store, rides: rides}
}
