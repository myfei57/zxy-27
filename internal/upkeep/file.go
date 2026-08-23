package upkeep

import (
	"context"
	"errors"
	"fmt"
)

// writeReportFile durably stores the generated report content.
func (s *Service) writeReportFile(ctx context.Context, reportID, content string) error {
	return s.store.SaveReportFile(ctx, reportID, content)
}

// composeReport renders the report body from live ride records.
func (s *Service) composeReport(ctx context.Context, report Report) (string, error) {
	records, err := s.rides.ListRides(ctx, report.ElevatorID)
	if err != nil {
		return "", err
	}
	faults := 0
	distance := 0
	for _, rec := range records {
		distance += rec.Distance
		if rec.Kind == "fault" {
			faults++
		}
	}
	return fmt.Sprintf(
		"电梯 %s %s 维保报告：乘梯 %d 次，故障 %d 次，累计里程 %d 米",
		report.ElevatorID, report.Period, len(records), faults, distance,
	), nil
}

// Download returns the report file only for completed reports.
func (s *Service) Download(ctx context.Context, reportID string) (string, error) {
	report, err := s.store.ReportMeta(ctx, reportID)
	if err != nil {
		return "", err
	}
	if report.Status != ReportDone {
		return "", errors.New("upkeep: report is not finished")
	}
	return s.store.ReportFile(ctx, reportID)
}
