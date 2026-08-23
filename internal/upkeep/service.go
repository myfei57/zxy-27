package upkeep

import (
	"context"
	"time"
)

// Reports returns every maintenance report.
func (s *Service) Reports(ctx context.Context) ([]Report, error) {
	return s.store.Reports(ctx)
}

// Windows returns every inspection window.
func (s *Service) Windows(ctx context.Context) ([]Window, error) {
	return s.store.Windows(ctx)
}

// GetReport returns one maintenance report by id.
func (s *Service) GetReport(ctx context.Context, reportID string) (Report, error) {
	return s.store.ReportMeta(ctx, reportID)
}

func now() string {
	return time.Now().Format(time.RFC3339)
}
