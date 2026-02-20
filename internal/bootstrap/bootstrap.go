package bootstrap

import (
	"github.com/mytheresa/go-hiring-challenge/config"
	"github.com/mytheresa/go-hiring-challenge/internal/api/http/handlers"
	"github.com/mytheresa/go-hiring-challenge/internal/api/http/middleware"
	"github.com/mytheresa/go-hiring-challenge/internal/database"
	"github.com/mytheresa/go-hiring-challenge/internal/pkg/router"
	"github.com/mytheresa/go-hiring-challenge/internal/repository"
	"github.com/mytheresa/go-hiring-challenge/internal/routes"
	"github.com/mytheresa/go-hiring-challenge/internal/services"
	"github.com/mytheresa/go-hiring-challenge/pkg/logger"
	"go.uber.org/fx"
)

func HTTPApp() *fx.App {
	return fx.New(
		config.Module,
		logger.Module,
		database.Module,
		repository.Module,
		services.Module,
		middleware.Module,
		router.Module,
		handlers.Module,
		routes.Module,
		fx.Provide(NewHTTPServer),
		fx.Invoke(RunHTTPServer),
	)
}

func SeedApp() *fx.App {
	return fx.New(
		config.Module,
		logger.Module,
		database.Module,
		repository.Module,
		fx.Invoke(RunSeeder),
	)
}
