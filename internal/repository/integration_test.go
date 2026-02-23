package repository_test

import (
	"context"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mytheresa/go-hiring-challenge/internal/bootstrap"
	"github.com/mytheresa/go-hiring-challenge/internal/database"
	"github.com/mytheresa/go-hiring-challenge/internal/repository"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

const integrationDSNEnv = "INTEGRATION_TEST_DSN"

func setupIntegrationDB(t *testing.T) *gorm.DB {
	t.Helper()

	dsn := strings.TrimSpace(os.Getenv(integrationDSNEnv))
	if dsn == "" {
		t.Skip("set INTEGRATION_TEST_DSN to run integration tests")
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatalf("failed to open db: %v", err)
	}

	seedIntegrationDB(t, db)

	t.Cleanup(func() {
		sqlDB, err := db.DB()
		if err != nil {
			t.Fatalf("failed to get sql db: %v", err)
		}
		if err := sqlDB.Close(); err != nil {
			t.Fatalf("failed to close db: %v", err)
		}
	})

	return db
}

func seedIntegrationDB(t *testing.T, db *gorm.DB) {
	t.Helper()

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	migrationsDir := filepath.Join("..", "..", "migrations", "postgresql")
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("failed to get sql db: %v", err)
	}

	migrator := database.NewMigratorWithSQLDB(sqlDB, migrationsDir)
	if err := migrator.SetDialect("postgres"); err != nil {
		t.Fatalf("failed to set migrator dialect: %v", err)
	}

	if err := bootstrap.RunMigrationsAndSeed(context.Background(), db, migrator, logger); err != nil {
		t.Fatalf("failed to migrate and seed integration db: %v", err)
	}
}

func TestProductsRepository_Integration_GetByCode(t *testing.T) {
	db := setupIntegrationDB(t)
	repo := repository.NewProductsRepository(db)

	product, err := repo.GetByCode(context.Background(), "PROD001")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if product == nil || product.Code != "PROD001" {
		t.Fatalf("unexpected product response: %+v", product)
	}
}

func TestCategoriesRepository_Integration_List(t *testing.T) {
	db := setupIntegrationDB(t)
	repo := repository.NewCategoriesRepository(db)

	categories, err := repo.GetAll(context.Background())
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(categories) != 3 {
		t.Fatalf("expected 3 seeded categories, got %d", len(categories))
	}
}
