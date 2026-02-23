package logger

import (
	"log/slog"
	"os"

	"go.uber.org/fx"
)

func New() *slog.Logger {
	handler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo})
	return slog.New(handler)
}

var Module = fx.Module("logger", fx.Provide(New))
