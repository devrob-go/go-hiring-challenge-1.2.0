package router

import (
	"log/slog"

	"github.com/gin-gonic/gin"
	"github.com/mytheresa/go-hiring-challenge/config"
	"github.com/mytheresa/go-hiring-challenge/internal/api/http/middleware"
	"go.uber.org/fx"
)

type Router = gin.Engine

func NewRouter(_ *config.Config, logger *slog.Logger) *Router {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(middleware.ErrorHandler())
	r.RedirectTrailingSlash = false
	r.RedirectFixedPath = true
	r.HandleMethodNotAllowed = true
	r.RemoveExtraSlash = true
	r.Use(
		middleware.RequestID(),
		middleware.RequestLogger(logger),
		middleware.CORS(),
		gin.Recovery(),
	)
	return r
}

var Module = fx.Module("router", fx.Provide(NewRouter))
