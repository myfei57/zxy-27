package upkeep

import (
	"context"

	"github.com/google/uuid"
)

// ReportStatus tracks whether a maintenance report file is complete.
type ReportStatus string

const (
	ReportPending ReportStatus = "pending"
	ReportDone    ReportStatus = "done"
)

// Report is the metadata of one maintenance report.
type Report struct {
	ID         string       `json:"id"`
	ElevatorID string       `json:"elevator_id"`
	Title      string       `json:"title"`
	Period     string       `json:"period"`
	Status     ReportStatus `json:"status"`
	At         string       `json:"at"`
}

// StartReport creates a pending maintenance report.
func (s *Service) StartReport(ctx context.Context, elevatorID, title, period string) (Report, error) {
	report := Report{
		ID:         uuid.NewString(),
		ElevatorID: elevatorID,
		Title:      title,
		Period:     period,
		Status:     ReportPending,
		At:         now(),
	}
	if err := s.store.SaveReportMeta(ctx, report); err != nil {
		return Report{}, err
	}
	return report, nil
}

// Build completes the report metadata before the report file is written.
func (s *Service) Build(ctx context.Context, reportID string) error {
	report, err := s.store.ReportMeta(ctx, reportID)
	if err != nil {
		return err
	}
	if report.Status == ReportDone {
		return nil
	}
	report.Status = ReportDone
	if err := s.store.SaveReportMeta(ctx, report); err != nil {
		return err
	}
	content, err := s.composeReport(ctx, report)
	if err != nil {
		return err
	}
	return s.writeReportFile(ctx, report.ID, content)
}
