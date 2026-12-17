package outbox

import (
	"encoding/json"
	"time"
)

type Status string

const (
	PENDING    Status = "PENDING"
	PROCESSING Status = "PROCESSING"
	COMPLETED  Status = "COMPLETED"
	FAILED     Status = "FAILED"
)

var statusSlices = []Status{PENDING, PROCESSING, COMPLETED, FAILED}

func (s Status) String() string {
	return string(s)
}

type Outbox struct {
	Id          int
	Status      Status
	Model       string
	Payload     []byte
	CompletedAt *time.Time
	CreatedAt   time.Time
}

func New(model string, payload any) (*Outbox, error) {
	b, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	return &Outbox{
		CreatedAt: time.Now(),
		Status:    PENDING,
		Model:     model,
		Payload:   b,
	}, nil
}
