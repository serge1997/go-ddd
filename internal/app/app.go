package app

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/go-chi/chi/v5"
	"github.com/serge1997/go-ddd/internal/provider"
	"github.com/serge1997/go-ddd/internal/shared/logger"
	"github.com/serge1997/go-ddd/internal/worker"
)

type App struct {
	*chi.Mux
	server  *http.Server
	workers []worker.Worker
	infra   *provider.InfraProvider
}

func New() *App {
	a := &App{
		server: &http.Server{},
		Mux:    chi.NewRouter(),
	}
	a.server.Handler = a.Mux
	fmt.Println("App initialized", len(a.workers), "workers registered")
	return a
}

func (a *App) Listen(port string) error {
	a.server.Addr = fmt.Sprintf(":%s", port)
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, os.Kill, syscall.SIGTERM)
	defer cancel()
	defer a.server.Close()
	pooler := worker.NewPooler(logger.New("worker pooler"), a.workers...)
	pooler.Pool(ctx)
	go func() {
		<-ctx.Done()
		log.Println("App is shutting down")
		a.server.Shutdown(ctx)
	}()
	return a.server.ListenAndServe()
}

func (a *App) WorkerRegister(providers ...worker.Worker) {
	a.workers = append(a.workers, providers...)
}

func (a *App) Infra() *provider.InfraProvider {
	return a.infra
}

func (a *App) SetInfra(inf *provider.InfraProvider) {
	a.infra = inf
}
