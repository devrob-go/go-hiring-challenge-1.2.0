package bootstrap

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/mytheresa/go-hiring-challenge/config"
	"go.uber.org/fx"
)

type HTTPServer struct {
	server *http.Server
	errCh  chan error
}

func NewHTTPServer(router *gin.Engine, cfg *config.Config) *HTTPServer {
	return &HTTPServer{
		server: &http.Server{
			Addr:              cfg.HTTPAddress(),
			Handler:           router,
			ReadHeaderTimeout: 5 * time.Second,
		},
		errCh: make(chan error, 1),
	}
}

func RunHTTPServer(
	lc fx.Lifecycle,
	httpServer *HTTPServer,
	cfg *config.Config,
	logger *slog.Logger,
	shutdowner fx.Shutdowner,
) {
	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			logger.Info("starting HTTP server", slog.String("address", cfg.HTTPAddress()))
			go func() {
				if err := httpServer.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
					logger.Error("HTTP server error", slog.Any("error", err))
					select {
					case httpServer.errCh <- err:
					default:
					}
					_ = shutdowner.Shutdown()
				}
			}()

			select {
			case err := <-httpServer.errCh:
				return err
			case <-time.After(100 * time.Millisecond):
				return nil
			case <-ctx.Done():
				return ctx.Err()
			}
		},
		OnStop: func(ctx context.Context) error {
			logger.Info("shutting down HTTP server")
			shutdownCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
			defer cancel()
			return httpServer.server.Shutdown(shutdownCtx)
		},
	})
}
