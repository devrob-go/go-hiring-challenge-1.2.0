package database

import (
	"context"
	"io"
	"log/slog"
	"path/filepath"
	"testing"

	"go.uber.org/fx"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

type lifecycleRecorder struct {
	hooks []fx.Hook
}

func (r *lifecycleRecorder) Append(hook fx.Hook) {
	r.hooks = append(r.hooks, hook)
}

func TestRegisterLifecycle_StartAndStop(t *testing.T) {
	t.Parallel()

	gdb, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "lifecycle.db")), &gorm.Config{})
	if err != nil {
		t.Fatalf("failed to open sqlite gorm db: %v", err)
	}

	db := &Database{DB: gdb}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	lc := &lifecycleRecorder{}

	RegisterLifecycle(lc, db, logger)

	if len(lc.hooks) != 1 {
		t.Fatalf("expected one lifecycle hook, got: %d", len(lc.hooks))
	}

	ctx := context.Background()
	if err := lc.hooks[0].OnStart(ctx); err != nil {
		t.Fatalf("expected OnStart to succeed, got: %v", err)
	}
	if err := lc.hooks[0].OnStop(ctx); err != nil {
		t.Fatalf("expected OnStop to succeed, got: %v", err)
	}

	sqlDB, err := gdb.DB()
	if err != nil {
		t.Fatalf("failed to get sql db after stop: %v", err)
	}
	if err := sqlDB.PingContext(ctx); err == nil {
		t.Fatal("expected ping to fail after stop closes the connection")
	}
}
