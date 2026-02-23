package bootstrap

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/mytheresa/go-hiring-challenge/internal/database"
	"github.com/mytheresa/go-hiring-challenge/internal/models"
	"github.com/shopspring/decimal"
	"go.uber.org/fx"
	"gorm.io/gorm"
)

func RunSeeder(lc fx.Lifecycle, db *gorm.DB, migrator *database.Migrator, shutdowner fx.Shutdowner, logger *slog.Logger) {
	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			if err := RunMigrationsAndSeed(ctx, db, migrator, logger); err != nil {
				return err
			}

			go func() {
				_ = shutdowner.Shutdown()
			}()

			return nil
		},
		OnStop: func(ctx context.Context) error {
			return nil
		},
	})
}

func RunMigrationsAndSeed(ctx context.Context, db *gorm.DB, migrator *database.Migrator, logger *slog.Logger) error {
	if err := migrator.Up(); err != nil {
		logger.Error("failed to run goose up migrations", slog.Any("error", err))
		return err
	}

	logger.Info("executed goose up migrations")
	return SeedDatabase(ctx, db, logger)
}

func SeedDatabase(ctx context.Context, db *gorm.DB, logger *slog.Logger) error {
	return db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := clearSeedTables(tx); err != nil {
			return err
		}

		categories := []models.Category{
			{Code: "CLOTHING", Name: "Clothing"},
			{Code: "SHOES", Name: "Shoes"},
			{Code: "ACCESSORIES", Name: "Accessories"},
		}

		if err := tx.Create(&categories).Error; err != nil {
			return fmt.Errorf("insert categories: %w", err)
		}

		categoryIDs := make(map[string]uint, len(categories))
		for _, category := range categories {
			categoryIDs[category.Code] = category.ID
		}

		seedProducts := []struct {
			Code         string
			Price        string
			CategoryCode string
		}{
			{Code: "PROD001", Price: "10.99", CategoryCode: "CLOTHING"},
			{Code: "PROD002", Price: "12.49", CategoryCode: "SHOES"},
			{Code: "PROD003", Price: "8.75", CategoryCode: "ACCESSORIES"},
			{Code: "PROD004", Price: "15.00", CategoryCode: "CLOTHING"},
			{Code: "PROD005", Price: "22.99", CategoryCode: "ACCESSORIES"},
			{Code: "PROD006", Price: "5.50", CategoryCode: "SHOES"},
			{Code: "PROD007", Price: "18.20", CategoryCode: "CLOTHING"},
			{Code: "PROD008", Price: "9.99", CategoryCode: "ACCESSORIES"},
		}

		products := make([]models.Product, 0, len(seedProducts))
		for _, product := range seedProducts {
			products = append(products, models.Product{
				Code:       product.Code,
				Price:      decimal.RequireFromString(product.Price),
				CategoryID: categoryIDs[product.CategoryCode],
			})
		}

		if err := tx.Create(&products).Error; err != nil {
			return fmt.Errorf("insert products: %w", err)
		}

		productIDs := make(map[string]uint, len(products))
		for _, product := range products {
			productIDs[product.Code] = product.ID
		}

		seedVariants := []struct {
			ProductCode string
			Name        string
			SKU         string
			Price       *string
		}{
			{ProductCode: "PROD001", Name: "Variant A", SKU: "SKU001A", Price: ptr("11.99")},
			{ProductCode: "PROD001", Name: "Variant B", SKU: "SKU001B"},
			{ProductCode: "PROD001", Name: "Variant C", SKU: "SKU001C"},
			{ProductCode: "PROD002", Name: "Variant A", SKU: "SKU002A"},
			{ProductCode: "PROD002", Name: "Variant B", SKU: "SKU002B"},
			{ProductCode: "PROD003", Name: "Variant A", SKU: "SKU003A", Price: ptr("8.99")},
			{ProductCode: "PROD004", Name: "Variant A", SKU: "SKU004A", Price: ptr("15.50")},
			{ProductCode: "PROD004", Name: "Variant B", SKU: "SKU004B", Price: ptr("16.00")},
			{ProductCode: "PROD004", Name: "Variant C", SKU: "SKU004C"},
			{ProductCode: "PROD004", Name: "Variant D", SKU: "SKU004D", Price: ptr("16.99")},
			{ProductCode: "PROD005", Name: "Variant A", SKU: "SKU005A", Price: ptr("23.99")},
			{ProductCode: "PROD005", Name: "Variant B", SKU: "SKU005B"},
			{ProductCode: "PROD005", Name: "Variant C", SKU: "SKU005C"},
			{ProductCode: "PROD005", Name: "Variant D", SKU: "SKU005D", Price: ptr("22.99")},
			{ProductCode: "PROD005", Name: "Variant E", SKU: "SKU005E", Price: ptr("23.49")},
			{ProductCode: "PROD005", Name: "Variant F", SKU: "SKU005F"},
			{ProductCode: "PROD007", Name: "Variant A", SKU: "SKU007A"},
			{ProductCode: "PROD007", Name: "Variant B", SKU: "SKU007B"},
			{ProductCode: "PROD007", Name: "Variant C", SKU: "SKU007C"},
			{ProductCode: "PROD007", Name: "Variant D", SKU: "SKU007D"},
			{ProductCode: "PROD007", Name: "Variant E", SKU: "SKU007E", Price: ptr("18.75")},
			{ProductCode: "PROD008", Name: "Variant A", SKU: "SKU008A", Price: ptr("10.49")},
		}

		variants := make([]models.Variant, 0, len(seedVariants))
		for _, variant := range seedVariants {
			var price *decimal.Decimal
			if variant.Price != nil {
				parsed := decimal.RequireFromString(*variant.Price)
				price = &parsed
			}

			variants = append(variants, models.Variant{
				ProductID: productIDs[variant.ProductCode],
				Name:      variant.Name,
				SKU:       variant.SKU,
				Price:     price,
			})
		}

		if len(variants) > 0 {
			if err := tx.Create(&variants).Error; err != nil {
				return fmt.Errorf("insert variants: %w", err)
			}
		}

		logger.Info("seeded database data", slog.Int("categories", len(categories)), slog.Int("products", len(products)), slog.Int("variants", len(variants)))
		return nil
	})
}

func ptr(value string) *string {
	return &value
}

func clearSeedTables(tx *gorm.DB) error {
	if err := tx.Exec("TRUNCATE TABLE product_variants, products, categories RESTART IDENTITY CASCADE").Error; err != nil {
		return fmt.Errorf("truncate tables: %w", err)
	}
	return nil
}
