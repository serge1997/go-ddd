package outbox

import "golang.org/x/net/context"

type OutboxRepository interface {
	Save(context.Context, Outbox) (Outbox, error)
	FindPending(context.Context) ([]Outbox, error)
}
