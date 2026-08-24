package store

// Repos bundles every file-backed repository created from one FileStore.
type Repos struct {
	Rides      *RideRepo
	Elevators  *ElevatorRepo
	Quotas     *QuotaRepo
	Audits     *AuditRepo
	Upkeep     *UpkeepRepo
	Parts      *PartRepo
	Rescues    *RescueRepo
	Namespaces *NsRepo
}

// NewRepos constructs the full repository set over one FileStore.
func NewRepos(db *FileStore) *Repos {
	return &Repos{
		Rides:      &RideRepo{db: db},
		Elevators:  &ElevatorRepo{db: db},
		Quotas:     &QuotaRepo{db: db},
		Audits:     &AuditRepo{db: db},
		Upkeep:     &UpkeepRepo{db: db},
		Parts:      &PartRepo{db: db},
		Rescues:    &RescueRepo{db: db},
		Namespaces: &NsRepo{db: db},
	}
}
