package part

import "context"

// Life computes the current life of a part by reading the live ride usage of
// its elevator, never a stale usage snapshot.
func (s *Service) Life(ctx context.Context, partID string) (int, error) {
	p, err := s.store.Part(ctx, partID)
	if err != nil {
		return 0, err
	}
	usage, err := s.usage.Current(ctx, p.ElevatorID)
	if err != nil {
		return 0, err
	}
	life := usage + p.Life
	if life > p.MaxLife {
		life = p.MaxLife
	}
	return life, nil
}
