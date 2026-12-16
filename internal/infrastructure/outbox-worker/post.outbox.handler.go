package outboxworker

import (
	"context"
	"time"

	"github.com/serge1997/go-ddd/internal/application/port"
	"github.com/serge1997/go-ddd/internal/domain/outbox"
)

type PostOutboxHanlder struct {
	repository outbox.OutboxRepository
	logger     port.Logger
}

func NewPostOutboxHandler(repository outbox.OutboxRepository, logger port.Logger) PostOutboxHanlder {
	return PostOutboxHanlder{repository, logger}
}

func (p PostOutboxHanlder) Handler(ctx context.Context) error {
	pendings, err := p.repository.FindPending(ctx)
	if err != nil {
		return err
	}
	if len(pendings) >= 1 {
		p.logger.Info("processing outbox")
	} else {
		p.logger.Warn("empty pending outbox")
	}
	return nil
}

func (p PostOutboxHanlder) Name() string {
	return "post outbox processor"
}

func (p PostOutboxHanlder) Interval() *time.Ticker {
	return time.NewTicker(time.Millisecond * 500)
}
