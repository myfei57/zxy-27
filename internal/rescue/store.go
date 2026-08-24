package rescue

import "context"

// Store is the persistence contract for rescues, notices and confirmations.
type Store interface {
	SaveRescue(ctx context.Context, rescue Rescue) error
	Rescue(ctx context.Context, id string) (Rescue, error)
	Rescues(ctx context.Context) ([]Rescue, error)
	AppendNotice(ctx context.Context, notice Notice) error
	Notices(ctx context.Context, rescueID string) ([]Notice, error)
	AppendConfirmation(ctx context.Context, confirmation Confirmation) error
	Confirmations(ctx context.Context, rescueID string) ([]Confirmation, error)
}

// Service manages the rescue notification and confirmation flow.
type Service struct {
	store    Store
	notifier Notifier
}

// NewService wires the rescue service to its persistence and notifier.
func NewService(store Store, notifier Notifier) *Service {
	return &Service{store: store, notifier: notifier}
}
