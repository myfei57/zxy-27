package part

import "context"

// List returns every tracked component.
func (s *Service) List(ctx context.Context) ([]Part, error) {
	return s.store.Parts(ctx)
}
