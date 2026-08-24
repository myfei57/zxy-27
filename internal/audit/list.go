package audit

import "context"

// List returns every audit event in append order.
func (s *Service) List(ctx context.Context) ([]Event, error) {
	return s.store.Audits(ctx)
}
