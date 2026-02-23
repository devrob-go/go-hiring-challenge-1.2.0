package bootstrap

import (
	"context"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/mytheresa/go-hiring-challenge/internal/database"
	"github.com/mytheresa/go-hiring-challenge/internal/models"
	"go.uber.org/fx"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

const seederIntegrationDSNEnv = "INTEGRATION_TEST_DSN"

type hookRecorder struct {
	hooks []fx.Hook
}

func (r *hookRecorder) Append(hook fx.Hook) {
	r.hooks = append(r.hooks, hook)
}

type shutdownerSpy struct {
	called chan struct{}
}

func (s *shutdownerSpy) Shutdown(...fx.ShutdownOption) error {
	select {
	case s.called <- struct{}{}:
	default:
	}
	return nil
}

func TestSeedDatabase_PopulatesExpectedData(t *testing.T) {
	db, migrator := setupSeederIntegrationDB(t)
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	if err := migrator.Up(); err != nil {
		t.Fatalf("failed to apply postgres migrations: %v", err)
	}
	if err := SeedDatabase(context.Background(), db, logger); err != nil {
		t.Fatalf("expected seed to succeed, got: %v", err)
	}

	assertSeededData(t, db)
}

func TestRunSeeder_RunsMigrationsAndSeedsWithoutError(t *testing.T) {
	db, migrator := setupSeederIntegrationDB(t)
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	recorder := &hookRecorder{}
	shutdownSpy := &shutdownerSpy{called: make(chan struct{}, 1)}

	RunSeeder(recorder, db, migrator, shutdownSpy, logger)

	if len(recorder.hooks) != 1 {
		t.Fatalf("expected one lifecycle hook, got: %d", len(recorder.hooks))
	}
	if err := recorder.hooks[0].OnStart(context.Background()); err != nil {
		t.Fatalf("expected RunSeeder OnStart to succeed, got: %v", err)
	}

	select {
	case <-shutdownSpy.called:
	case <-time.After(2 * time.Second):
		t.Fatal("expected shutdowner to be called")
	}

	assertSeededData(t, db)
}

func setupSeederIntegrationDB(t *testing.T) (*gorm.DB, *database.Migrator) {
	t.Helper()

	dsn := strings.TrimSpace(os.Getenv(seederIntegrationDSNEnv))
	if dsn == "" {
		t.Skip("set INTEGRATION_TEST_DSN to run seeder integration tests")
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatalf("failed to open postgres db: %v", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("failed to get sql db: %v", err)
	}
	t.Cleanup(func() {
		_ = sqlDB.Close()
	})

	migrationsDir := filepath.Join("..", "..", "migrations", "postgresql")
	migrator := database.NewMigratorWithSQLDB(sqlDB, migrationsDir)
	if err := migrator.SetDialect("postgres"); err != nil {
		t.Fatalf("failed to set migrator dialect: %v", err)
	}

	return db, migrator
}

func assertSeededData(t *testing.T, db *gorm.DB) {
	t.Helper()

	var categoryCount int64
	if err := db.Model(&models.Category{}).Count(&categoryCount).Error; err != nil {
		t.Fatalf("failed to count categories: %v", err)
	}
	if categoryCount != 3 {
		t.Fatalf("expected 3 categories, got %d", categoryCount)
	}

	var productCount int64
	if err := db.Model(&models.Product{}).Count(&productCount).Error; err != nil {
		t.Fatalf("failed to count products: %v", err)
	}
	if productCount != 8 {
		t.Fatalf("expected 8 products, got %d", productCount)
	}

	var variantCount int64
	if err := db.Model(&models.Variant{}).Count(&variantCount).Error; err != nil {
		t.Fatalf("failed to count variants: %v", err)
	}
	if variantCount != 22 {
		t.Fatalf("expected 22 variants, got %d", variantCount)
	}

	var prod001 models.Product
	if err := db.Preload("Variants").Where("code = ?", "PROD001").First(&prod001).Error; err != nil {
		t.Fatalf("failed to load PROD001: %v", err)
	}
	if len(prod001.Variants) != 3 {
		t.Fatalf("expected PROD001 to have 3 variants, got %d", len(prod001.Variants))
	}
}
