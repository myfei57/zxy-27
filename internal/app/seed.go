package app

import (
	"context"

	"elevator/internal/audit"
	"elevator/internal/elevator"
	"elevator/internal/part"
	"elevator/internal/ride"
)

// seed loads representative demo data so every console page and API has
// something meaningful to show on first boot.
func seed(ctx context.Context, s *Services) error {
	communities := []string{"金色家园", "滨江公馆"}
	communityIDs := make(map[string]string, len(communities))
	for _, name := range communities {
		created, err := s.NS.RegisterCommunity(ctx, name)
		if err != nil {
			return err
		}
		communityIDs[name] = created.ID
	}

	buildings := []struct{ community, name string }{
		{"金色家园", "五号楼"},
		{"金色家园", "六号楼"},
		{"滨江公馆", "一栋"},
	}
	buildingIDs := make(map[string]string, len(buildings))
	for _, row := range buildings {
		created, err := s.NS.RegisterBuilding(ctx, communityIDs[row.community], row.name, row.name+"西门")
		if err != nil {
			return err
		}
		buildingIDs[row.name] = created.ID
	}

	elevatorRows := []struct{ building, name string }{
		{"五号楼", "东梯"},
		{"五号楼", "西梯"},
		{"六号楼", "东梯"},
		{"一栋", "客梯"},
	}
	for _, row := range elevatorRows {
		el, err := s.Elevators.Register(ctx, elevator.RegisterInput{
			BuildingID: buildingIDs[row.building],
			Name:       row.name,
			QuotaLimit: 20,
		})
		if err != nil {
			return err
		}
		if err := s.Quotas.Init(ctx, el.ID, el.QuotaLimit); err != nil {
			return err
		}
		for _, pr := range []struct {
			name    string
			maxLife int
		}{
			{"钢丝绳", 300000},
			{"门机", 200000},
		} {
			if _, err := s.Parts.Register(ctx, part.RegisterInput{
				ElevatorID: el.ID,
				Name:       pr.name,
				MaxLife:    pr.maxLife,
			}); err != nil {
				return err
			}
		}
	}

	elevators, err := s.Elevators.List(ctx)
	if err != nil {
		return err
	}
	for i, el := range elevators {
		for day := 1; day <= 5; day++ {
			kind := "normal"
			distance := 300 + (i*7+day)*13
			if day == 3 && i == 0 {
				kind = "fault"
			}
			if err := s.Rides.Append(ctx, ride.Record{
				ElevatorID: el.ID,
				Kind:       kind,
				Direction:  "up",
				Distance:   distance,
			}); err != nil {
				return err
			}
		}
	}

	first := elevators[0]
	if err := s.Rides.ReportSegment(ctx, first.ID, 1, 8); err != nil {
		return err
	}

	rescued, err := s.Rescues.Trigger(ctx, elevators[1].ID, "轿厢困人")
	if err != nil {
		return err
	}
	if err := s.Rescues.Confirm(ctx, rescued.ID, "物业值班室"); err != nil {
		return err
	}
	if err := s.Rescues.Retry(ctx, rescued.ID); err != nil {
		return err
	}

	for _, el := range elevators[:2] {
		if _, err := s.Upkeep.CreatePlan(ctx, el.ID, 30); err != nil {
			return err
		}
		window, err := s.Upkeep.OpenWindow(ctx, el.ID, "2026-W33")
		if err != nil {
			return err
		}
		if err := s.Upkeep.CloseWindow(ctx, window.ID); err != nil {
			return err
		}
		report, err := s.Upkeep.StartReport(ctx, el.ID, "月度维保报告", "2026-08")
		if err != nil {
			return err
		}
		if err := s.Upkeep.Build(ctx, report.ID); err != nil {
			return err
		}
	}

	if err := s.Elevators.AppendAlarm(ctx, first.ID, "E110", "运行超速"); err != nil {
		return err
	}

	return s.Audits.Record(ctx, audit.Event{Kind: "system.startup", Detail: "seed data loaded"})
}
