package queue

import (
	"context"
	"time"

	"github.com/serge1997/go-ddd/internal/application/port"
)

type PostSqsConsumer struct {
	stream chan PostMessage
	logger port.Logger
}

func NewPostSqsConsumer(logger port.Logger) *PostSqsConsumer {
	return &PostSqsConsumer{
		stream: make(chan PostMessage, 100),
		logger: logger,
	}
}

type PostMessage struct {
	Id      string `json:"id"`
	Title   string `json:"title"`
	Content string `json:"content"`
	UserId  string `json:"user_id"`
}

func (p *PostSqsConsumer) Handler(ctx context.Context) error {
	p.logger.Info("PostConsumerAdapter is working...")
	return nil
}

func (p *PostSqsConsumer) Name() string {
	return "post sqs consumer"
}

func (p *PostSqsConsumer) Interval() *time.Ticker {
	return time.NewTicker(time.Millisecond * 1000)
}
