package app

import (
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
)

type app struct {
	*chi.Mux
	server *http.Server
}

func New() *app {
	a := &app{
		server: &http.Server{},
		Mux:    chi.NewRouter(),
	}
	a.server.Handler = a.Mux
	a.boostrap()
	return a
}

func (a *app) Listen(port string) error {
	a.server.Addr = fmt.Sprintf(":%s", port)
	return a.server.ListenAndServe()
}
