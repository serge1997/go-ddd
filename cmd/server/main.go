package main

import (
	"log"

	_ "ariga.io/atlas-provider-gorm/gormschema"
	"github.com/serge1997/go-ddd/internal/app"
	"github.com/serge1997/go-ddd/internal/bootstrap"
	outboxworker "github.com/serge1997/go-ddd/internal/infrastructure/outbox-worker"
	"github.com/serge1997/go-ddd/internal/infrastructure/queue"
	"github.com/serge1997/go-ddd/internal/shared/logger"
)

func main() {
	app := app.New()
	bootstrap.Boot(app)
	app.WorkerRegister(
		queue.NewPostSqsConsumer(logger.New("post sqs consumer")),
		outboxworker.NewPostOutboxHandler(
			app.Infra().Outbox,
			logger.New("post outbox handler"),
		),
	)
	log.Fatal(app.Listen("3000"))
}
