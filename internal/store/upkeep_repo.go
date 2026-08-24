package store

import (
	"context"

	"elevator/internal/upkeep"
)

// UpkeepRepo persists reports, report files, windows, summaries and plans.
type UpkeepRepo struct {
	db *FileStore
}

// SaveReportMeta atomically replaces the report metadata document.
func (r *UpkeepRepo) SaveReportMeta(ctx context.Context, report upkeep.Report) error {
	return r.db.Overwrite("reports/"+report.ID, report)
}

// ReportMeta reads one report metadata document.
func (r *UpkeepRepo) ReportMeta(ctx context.Context, id string) (upkeep.Report, error) {
	var report upkeep.Report
	if err := r.db.Read("reports/"+id, &report); err != nil {
		return upkeep.Report{}, err
	}
	return report, nil
}

// Reports lists every report metadata document.
func (r *UpkeepRepo) Reports(ctx context.Context) ([]upkeep.Report, error) {
	names, err := r.db.Names("reports")
	if err != nil {
		return nil, err
	}
	reports := make([]upkeep.Report, 0, len(names))
	for _, id := range names {
		report, err := r.ReportMeta(ctx, id)
		if err != nil {
			return nil, err
		}
		reports = append(reports, report)
	}
	return reports, nil
}

// SaveReportFile writes the raw report content atomically.
func (r *UpkeepRepo) SaveReportFile(ctx context.Context, id, content string) error {
	return r.db.WriteText("report-files/"+id, content)
}

// ReportFile reads the raw report content.
func (r *UpkeepRepo) ReportFile(ctx context.Context, id string) (string, error) {
	return r.db.ReadText("report-files/" + id)
}

// SaveWindow atomically replaces the inspection window document.
func (r *UpkeepRepo) SaveWindow(ctx context.Context, window upkeep.Window) error {
	return r.db.Overwrite("windows/"+window.ID, window)
}

// Window reads one inspection window document.
func (r *UpkeepRepo) Window(ctx context.Context, id string) (upkeep.Window, error) {
	var window upkeep.Window
	if err := r.db.Read("windows/"+id, &window); err != nil {
		return upkeep.Window{}, err
	}
	return window, nil
}

// Windows lists every inspection window.
func (r *UpkeepRepo) Windows(ctx context.Context) ([]upkeep.Window, error) {
	names, err := r.db.Names("windows")
	if err != nil {
		return nil, err
	}
	windows := make([]upkeep.Window, 0, len(names))
	for _, id := range names {
		window, err := r.Window(ctx, id)
		if err != nil {
			return nil, err
		}
		windows = append(windows, window)
	}
	return windows, nil
}

// SaveSummary atomically replaces the window summary document.
func (r *UpkeepRepo) SaveSummary(ctx context.Context, summary upkeep.Summary) error {
	return r.db.Overwrite("summaries/"+summary.ID, summary)
}

// Summaries lists every window summary.
func (r *UpkeepRepo) Summaries(ctx context.Context) ([]upkeep.Summary, error) {
	names, err := r.db.Names("summaries")
	if err != nil {
		return nil, err
	}
	summaries := make([]upkeep.Summary, 0, len(names))
	for _, id := range names {
		var summary upkeep.Summary
		if err := r.db.Read("summaries/"+id, &summary); err != nil {
			return nil, err
		}
		summaries = append(summaries, summary)
	}
	return summaries, nil
}

// SavePlan atomically replaces the maintenance plan document.
func (r *UpkeepRepo) SavePlan(ctx context.Context, plan upkeep.Plan) error {
	return r.db.Overwrite("plans/"+plan.ID, plan)
}

// Plans lists every maintenance plan.
func (r *UpkeepRepo) Plans(ctx context.Context) ([]upkeep.Plan, error) {
	names, err := r.db.Names("plans")
	if err != nil {
		return nil, err
	}
	plans := make([]upkeep.Plan, 0, len(names))
	for _, id := range names {
		var plan upkeep.Plan
		if err := r.db.Read("plans/"+id, &plan); err != nil {
			return nil, err
		}
		plans = append(plans, plan)
	}
	return plans, nil
}
