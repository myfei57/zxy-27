package part

import "context"

// Life returns the life snapshot stored on the part record.
func (s *Service) Life(ctx context.Context, partID string) (int, error) {
	p, err := s.store.Part(ctx, partID)
	if err != nil {
		return 0, err
	}
	return p.Life, nil
}
