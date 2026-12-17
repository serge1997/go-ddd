package app

import (
	"github.com/go-chi/chi/v5/middleware"
	"github.com/serge1997/go-ddd/internal/database"
	"github.com/serge1997/go-ddd/internal/provider"
	"github.com/serge1997/go-ddd/internal/routes"
)

func (a *app) boostrap() {
	infra, err := provider.NewInfraProvider(database.Db)
	if err != nil {
		panic(err)
	}
	a.infra = infra
	uc, err := provider.NewUseCaseProvider(infra)
	if err != nil {
		panic(err)
	}

	//routers
	a.Mux.Use(middleware.Logger)
	routes.UserRouter(a.Mux, uc.User)
	routes.PostRouter(a.Mux, uc.Post)
	routes.CommentRouter(a.Mux, uc.Comment)
}
