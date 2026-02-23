package repository

import (
	"context"
	"errors"

	"github.com/mytheresa/go-hiring-challenge/internal/models"
	"github.com/mytheresa/go-hiring-challenge/internal/pkg/apperrors"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type ProductsListParams struct {
	Offset        int
	Limit         int
	CategoryCode  string
	PriceLessThan *decimal.Decimal
}

type ProductsRepository interface {
	List(ctx context.Context, params ProductsListParams) ([]models.Product, int64, error)
	GetByCode(ctx context.Context, code string) (*models.Product, error)
}

type productsRepository struct {
	db *gorm.DB
}

func NewProductsRepository(db *gorm.DB) ProductsRepository {
	return &productsRepository{db: db}
}

func (r *productsRepository) List(ctx context.Context, params ProductsListParams) ([]models.Product, int64, error) {
	if params.Offset < 0 {
		params.Offset = 0
	}
	if params.Limit < 1 {
		params.Limit = 10
	}
	if params.Limit > 100 {
		params.Limit = 100
	}

	base := r.db.WithContext(ctx).
		Model(&models.Product{}).
		Joins("JOIN categories ON categories.id = products.category_id")

	if params.CategoryCode != "" {
		base = base.Where("LOWER(categories.code) = LOWER(?)", params.CategoryCode)
	}
	if params.PriceLessThan != nil {
		base = base.Where("products.price < ?", *params.PriceLessThan)
	}

	var total int64
	if err := base.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var products []models.Product
	err := base.
		Preload("Category").
		Order("products.code ASC").
		Offset(params.Offset).
		Limit(params.Limit).
		Find(&products).Error
	if err != nil {
		return nil, 0, err
	}

	return products, total, nil
}

func (r *productsRepository) GetByCode(ctx context.Context, code string) (*models.Product, error) {
	var product models.Product
	err := r.db.WithContext(ctx).
		Preload("Category").
		Preload("Variants", func(db *gorm.DB) *gorm.DB {
			return db.Order("product_variants.id ASC")
		}).
		Where("code = ?", code).
		First(&product).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.NotFound("product")
		}
		return nil, err
	}
	return &product, nil
}
