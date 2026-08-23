package ride

import "context"

// Store is the persistence contract the ride service depends on.
type Store interface {
	AppendRide(ctx context.Context, rec Record) error
	Rides(ctx context.Context, elevatorID string) ([]Record, error)
	LoadCursor(ctx context.Context) (int, error)
	SaveCursor(ctx context.Context, value int) error
	AppendAck(ctx context.Context, ack Ack) error
	LoadGatewayCursor(ctx context.Context) (int, error)
	SaveGatewayCursor(ctx context.Context, value int) error
}

// AuditRecorder is called after a ride record becomes durable.
type AuditRecorder interface {
	RecordRideSuccess(ctx context.Context, rec Record) error
}

// Service coordinates ride records, the delivery cursor and gateway acks.
type Service struct {
	store Store
	audit AuditRecorder
}

// NewService wires the ride service to its persistence and audit peers.
func NewService(store Store, audit AuditRecorder) *Service {
	return &Service{store: store, audit: audit}
}
