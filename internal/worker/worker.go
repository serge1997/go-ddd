package worker

import (
	"context"
	"time"
)

type Worker interface {
	Handler(context.Context) error
	Name() string
	Interval() *time.Ticker
}
