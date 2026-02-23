package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/mytheresa/go-hiring-challenge/internal/api/http/handlers"
	"github.com/mytheresa/go-hiring-challenge/internal/pkg/router"
	"go.uber.org/fx"
)

// Skipping versioning as specification doesn't mention it, but can be easily added in the future if needed.
const apiV1Prefix = ""

type APIRoutesParams struct {
	fx.In

	Router            *router.Router
	IndexHandler      *handlers.IndexHandler
	CatalogHandler    *handlers.CatalogHandler
	CategoriesHandler *handlers.CategoriesHandler
}

type APIRoutes struct {
	router            *router.Router
	indexHandler      *handlers.IndexHandler
	catalogHandler    *handlers.CatalogHandler
	categoriesHandler *handlers.CategoriesHandler
}

func NewRoutes(params APIRoutesParams) *APIRoutes {
	return &APIRoutes{
		router:            params.Router,
		indexHandler:      params.IndexHandler,
		catalogHandler:    params.CatalogHandler,
		categoriesHandler: params.CategoriesHandler,
	}
}

func (r *APIRoutes) Register() {
	v1 := r.router.Group(apiV1Prefix)

	r.registerPublicRoutes(v1)
	r.registerCatalogRoutes(v1)
	r.registerCategoryRoutes(v1)
}

func (r *APIRoutes) registerPublicRoutes(v1 *gin.RouterGroup) {
	v1.GET("/health", r.indexHandler.Health)
}

func (r *APIRoutes) registerCatalogRoutes(v1 *gin.RouterGroup) {
	calalog := v1.Group("/catalog")
	calalog.GET("", r.catalogHandler.List)
	calalog.GET("/:code", r.catalogHandler.GetByCode)
}

func (r *APIRoutes) registerCategoryRoutes(v1 *gin.RouterGroup) {
	catagories := v1.Group("/categories")
	catagories.GET("", r.categoriesHandler.List)
	catagories.POST("", r.categoriesHandler.Create)
}
