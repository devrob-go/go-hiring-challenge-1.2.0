package middleware

import (
	"log/slog"
	"time"

	"github.com/gin-gonic/gin"
)

func RequestLogger(logger *slog.Logger) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		startedAt := time.Now()
		ctx.Next()

		path := ctx.FullPath()
		if path == "" {
			path = ctx.Request.URL.Path
		}

		args := []any{
			slog.String("request_id", RequestIDFromContext(ctx)),
			slog.String("method", ctx.Request.Method),
			slog.String("path", path),
			slog.Int("status", ctx.Writer.Status()),
			slog.Int("bytes", ctx.Writer.Size()),
			slog.Duration("latency", time.Since(startedAt)),
			slog.String("client_ip", ctx.ClientIP()),
		}
		if len(ctx.Errors) > 0 {
			args = append(args, slog.String("errors", ctx.Errors.String()))
		}

		logger.Info("http request", args...)
	}
}
