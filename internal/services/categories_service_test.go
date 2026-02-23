package services

import (
	"context"
	"errors"
	"testing"

	"github.com/mytheresa/go-hiring-challenge/internal/models"
	"github.com/mytheresa/go-hiring-challenge/internal/pkg/apperrors"
	"github.com/mytheresa/go-hiring-challenge/internal/request"
)

type categoriesRepositoryMock struct {
	getAllFn func(ctx context.Context) ([]models.Category, error)
	createFn func(ctx context.Context, category *models.Category) error
}

func (m *categoriesRepositoryMock) GetAll(ctx context.Context) ([]models.Category, error) {
	if m.getAllFn == nil {
		return nil, nil
	}
	return m.getAllFn(ctx)
}

func (m *categoriesRepositoryMock) Create(ctx context.Context, category *models.Category) error {
	if m.createFn == nil {
		return nil
	}
	return m.createFn(ctx, category)
}

func TestCategoriesServiceList(t *testing.T) {
	service := NewCategoriesService(&categoriesRepositoryMock{
		getAllFn: func(_ context.Context) ([]models.Category, error) {
			return []models.Category{
				{Code: "CLOTHING", Name: "Clothing"},
			}, nil
		},
	})

	result, err := service.List(context.Background())
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if len(result.Categories) != 1 || result.Categories[0].Code != "CLOTHING" {
		t.Fatalf("unexpected categories response: %+v", result)
	}
}

func TestCategoriesServiceCreate(t *testing.T) {
	service := NewCategoriesService(&categoriesRepositoryMock{
		createFn: func(_ context.Context, category *models.Category) error {
			if category.Code != "SHOES" || category.Name != "Shoes" {
				t.Fatalf("unexpected category payload: %+v", category)
			}
			return nil
		},
	})

	result, err := service.Create(context.Background(), &request.CreateCategoryRequest{
		Code: " SHOES ",
		Name: " Shoes ",
	})
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if result.Code != "SHOES" || result.Name != "Shoes" {
		t.Fatalf("unexpected created category: %+v", result)
	}
}

func TestCategoriesServiceCreate_Validation(t *testing.T) {
	service := NewCategoriesService(&categoriesRepositoryMock{})

	_, err := service.Create(context.Background(), &request.CreateCategoryRequest{})
	if !errors.Is(err, apperrors.ErrValidation) {
		t.Fatalf("expected validation error, got: %v", err)
	}
}
