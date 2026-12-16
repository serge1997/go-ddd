package outbox

type Outbox struct {
	ID      string
	Payload []byte
}
