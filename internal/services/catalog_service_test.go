package services

import (
	"context"
	"errors"
	"testing"

	"github.com/mytheresa/go-hiring-challenge/internal/models"
	"github.com/mytheresa/go-hiring-challenge/internal/repository"
	"github.com/mytheresa/go-hiring-challenge/internal/request"
	"github.com/shopspring/decimal"
)

type productsRepositoryMock struct {
	listFn      func(ctx context.Context, params repository.ProductsListParams) ([]models.Product, int64, error)
	getByCodeFn func(ctx context.Context, code string) (*models.Product, error)
}

func (m *productsRepositoryMock) List(ctx context.Context, params repository.ProductsListParams) ([]models.Product, int64, error) {
	if m.listFn == nil {
		return nil, 0, nil
	}
	return m.listFn(ctx, params)
}

func (m *productsRepositoryMock) GetByCode(ctx context.Context, code string) (*models.Product, error) {
	if m.getByCodeFn == nil {
		return nil, nil
	}
	return m.getByCodeFn(ctx, code)
}

func TestCatalogServiceList(t *testing.T) {
	mock := &productsRepositoryMock{
		listFn: func(_ context.Context, params repository.ProductsListParams) ([]models.Product, int64, error) {
			if params.Offset != 0 || params.Limit != 10 {
				t.Fatalf("unexpected pagination params: %+v", params)
			}

			price := decimal.RequireFromString("10.99")
			return []models.Product{
				{
					Code:  "PROD001",
					Price: price,
					Category: &models.Category{
						Code: "CLOTHING",
						Name: "Clothing",
					},
				},
			}, 1, nil
		},
	}

	service := NewCatalogService(mock)
	result, err := service.List(context.Background(), nil)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	if result.Total != 1 {
		t.Fatalf("expected total 1, got %d", result.Total)
	}
	if len(result.Products) != 1 || result.Products[0].Price != "10.99" {
		t.Fatalf("unexpected products response: %+v", result.Products)
	}
}

func TestCatalogServiceGetByCode_InheritsVariantPrice(t *testing.T) {
	mock := &productsRepositoryMock{
		getByCodeFn: func(_ context.Context, code string) (*models.Product, error) {
			if code != "PROD001" {
				t.Fatalf("unexpected product code: %s", code)
			}

			price := decimal.RequireFromString("10.99")
			return &models.Product{
				Code:  "PROD001",
				Price: price,
				Category: &models.Category{
					Code: "CLOTHING",
					Name: "Clothing",
				},
				Variants: []models.Variant{
					{Name: "A", SKU: "SKU-A", Price: nil},
				},
			}, nil
		},
	}

	service := NewCatalogService(mock)
	result, err := service.GetByCode(context.Background(), "PROD001")
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	if len(result.Variants) != 1 {
		t.Fatalf("expected 1 variant, got %d", len(result.Variants))
	}
	if result.Variants[0].Price != "10.99" {
		t.Fatalf("expected inherited price 10.99, got %s", result.Variants[0].Price)
	}
}

func TestCatalogServiceGetByCode_PropagatesError(t *testing.T) {
	expectedErr := errors.New("db failure")
	mock := &productsRepositoryMock{
		getByCodeFn: func(_ context.Context, _ string) (*models.Product, error) {
			return nil, expectedErr
		},
	}

	service := NewCatalogService(mock)
	_, err := service.GetByCode(context.Background(), "PROD001")
	if !errors.Is(err, expectedErr) {
		t.Fatalf("expected %v, got %v", expectedErr, err)
	}
}

func TestCatalogServiceList_ForwardsFilters(t *testing.T) {
	mock := &productsRepositoryMock{
		listFn: func(_ context.Context, params repository.ProductsListParams) ([]models.Product, int64, error) {
			if params.Offset != 3 || params.Limit != 5 || params.CategoryCode != "SHOES" {
				t.Fatalf("unexpected params: %+v", params)
			}
			if params.PriceLessThan == nil || params.PriceLessThan.StringFixed(2) != "20.00" {
				t.Fatalf("unexpected price filter: %+v", params.PriceLessThan)
			}
			return []models.Product{}, 0, nil
		},
	}

	price := decimal.RequireFromString("20.00")
	req := &request.CatalogListRequest{
		Offset:        3,
		Limit:         5,
		Category:      "SHOES",
		PriceLessThan: &price,
	}

	service := NewCatalogService(mock)
	if _, err := service.List(context.Background(), req); err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
}
