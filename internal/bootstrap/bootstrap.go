package bootstrap

import (
	"github.com/go-chi/chi/middleware"
	"github.com/serge1997/go-ddd/internal/app"
	"github.com/serge1997/go-ddd/internal/database"
	"github.com/serge1997/go-ddd/internal/provider"
	"github.com/serge1997/go-ddd/internal/routes"
)

func Boot(app *app.App) {
	infra, err := provider.NewInfraProvider(database.Db)
	if err != nil {
		panic(err)
	}
	uc, err := provider.NewUseCaseProvider(infra)
	if err != nil {
		panic(err)
	}
	app.SetInfra(infra)
	app.Mux.Use(middleware.Logger)
	routesRegister(app, uc)
}

func routesRegister(app *app.App, usecases *provider.UsecaseProvider) {
	routes.UserRouter(app.Mux, usecases.User)
	routes.PostRouter(app.Mux, usecases.Post)
	routes.CommentRouter(app.Mux, usecases.Comment)
}
