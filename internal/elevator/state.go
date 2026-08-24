package elevator

import "context"

// Current reads the live state of one elevator straight from the store.
func (s *Service) Current(ctx context.Context, id string) (Elevator, error) {
	return s.store.Elevator(ctx, id)
}

// transitionAllowed implements the elevator lifecycle
// running -> fault -> maintenance -> normal -> running.
func (s *Service) transitionAllowed(from, to State) bool {
	switch to {
	case StateFault:
		return from == StateRunning || from == StateNormal
	case StateMaintenance:
		return from == StateRunning || from == StateFault
	case StateNormal:
		return from == StateMaintenance
	case StateRunning:
		return from == StateNormal
	default:
		return false
	}
}
