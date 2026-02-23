package database

import "go.uber.org/fx"

var Module = fx.Module("database",
	fx.Provide(NewDatabase),
	fx.Provide(NewGormDB),
	fx.Provide(NewMigrator),
	fx.Invoke(RegisterLifecycle),
)
