package worker

import (
	"context"
	"fmt"
	"time"

	"github.com/serge1997/go-ddd/internal/application/port"
)

type Pooler struct {
	ws     []Worker
	logger port.Logger
}

func NewPooler(logger port.Logger, workers ...Worker) *Pooler {
	return &Pooler{
		ws:     workers,
		logger: logger,
	}
}

func (p *Pooler) Pool(ctx context.Context) {
	if len(p.ws) == 0 {
		return
	}
	for _, w := range p.ws {
		p.logger.Info(fmt.Sprintf("Starting worker: %s", w.Name()))
		go func(worker Worker) {
			interval := worker.Interval()
			for {
				zeroSignal := time.NewTicker(time.Second * 5)
				select {
				case <-ctx.Done():
					return
				case <-zeroSignal.C:
					time.Sleep(time.Millisecond * 1000)
					continue
				case <-interval.C:
					if err := worker.Handler(ctx); err != nil {
						p.logger.Error(err)
					}
				}
			}
		}(w)
	}
}
