package outbox

import "golang.org/x/net/context"

type OutboxCreatePayload struct {
	Model   string
	Payload any
}
type OutboxRepository interface {
	Save(context.Context, *OutboxCreatePayload) (*Outbox, error)
	FindPending(context.Context, string) ([]Outbox, error)
}
