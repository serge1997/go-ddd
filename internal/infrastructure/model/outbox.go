package model

type Outbox struct {
}

func (o *Outbox) TableName() string {
	return "outbox"
}

func NewOutboxModel() *Outbox {
	return &Outbox{}
}
