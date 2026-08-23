package rescue

import "context"

// Notifier delivers one rescue notification to the outside world.
type Notifier interface {
	Notify(ctx context.Context, notice Notice) error
}
