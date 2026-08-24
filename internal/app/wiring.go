package app

import (
	"context"

	"elevator/internal/audit"
	"elevator/internal/console"
	"elevator/internal/elevator"
	"elevator/internal/ns"
	"elevator/internal/part"
	"elevator/internal/quota"
	"elevator/internal/rescue"
	"elevator/internal/ride"
	"elevator/internal/store"
	"elevator/internal/upkeep"
)

// Services holds every domain service created from one file store.
type Services struct {
	NS        *ns.Service
	Elevators *elevator.Service
	Rides     *ride.Service
	Upkeep    *upkeep.Service
	Parts     *part.Service
	Rescues   *rescue.Service
	Quotas    *quota.Service
	Audits    *audit.Service
}

func buildServices(db *store.FileStore) (*Services, error) {
	repos := store.NewRepos(db)
	audits := audit.NewService(repos.Audits)
	rides := ride.NewService(repos.Rides, audits)
	quotas := quota.NewService(repos.Quotas)
	namespaces := ns.NewService(repos.Namespaces)
	elevators := elevator.NewService(repos.Elevators, rides, quotas)
	upkeepSvc := upkeep.NewService(repos.Upkeep, rides)
	parts := part.NewService(repos.Parts, rides)
	rescues := rescue.NewService(repos.Rescues, noticeWriter{db: db})
	return &Services{
		NS:        namespaces,
		Elevators: elevators,
		Rides:     rides,
		Upkeep:    upkeepSvc,
		Parts:     parts,
		Rescues:   rescues,
		Quotas:    quotas,
		Audits:    audits,
	}, nil
}

// ConsoleDeps adapts the service set to the console constructor.
func (s *Services) ConsoleDeps() console.Dependencies {
	return console.Dependencies{
		NS:        s.NS,
		Elevators: s.Elevators,
		Rides:     s.Rides,
		Upkeep:    s.Upkeep,
		Parts:     s.Parts,
		Rescues:   s.Rescues,
		Quotas:    s.Quotas,
		Audits:    s.Audits,
	}
}

// noticeWriter appends every rescue notification to a durable outbox file.
type noticeWriter struct {
	db *store.FileStore
}

func (w noticeWriter) Notify(ctx context.Context, notice rescue.Notice) error {
	return w.db.Append("outbox", notice)
}
