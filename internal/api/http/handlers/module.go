package handlers

import "go.uber.org/fx"

var Module = fx.Module("handlers",
	fx.Provide(NewIndexHandler),
	fx.Provide(NewCatalogHandler),
	fx.Provide(NewCategoriesHandler),
)
