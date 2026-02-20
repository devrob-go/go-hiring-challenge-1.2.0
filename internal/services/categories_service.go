package services

import (
	"context"

	"github.com/mytheresa/go-hiring-challenge/internal/pkg/apperrors"
	"github.com/mytheresa/go-hiring-challenge/internal/repository"
	"github.com/mytheresa/go-hiring-challenge/internal/request"
	"github.com/mytheresa/go-hiring-challenge/internal/resource"
)

type CategoriesUseCase interface {
	List(ctx context.Context) (resource.CategoriesList, error)
	Create(ctx context.Context, req *request.CreateCategoryRequest) (resource.Category, error)
}

type categoriesService struct {
	repo repository.CategoriesRepository
}

func NewCategoriesService(repo repository.CategoriesRepository) CategoriesUseCase {
	return &categoriesService{repo: repo}
}

func (s *categoriesService) List(ctx context.Context) (resource.CategoriesList, error) {
	categories, err := s.repo.GetAll(ctx)
	if err != nil {
		return resource.CategoriesList{}, err
	}

	return resource.NewCategoriesList(categories), nil
}

func (s *categoriesService) Create(ctx context.Context, req *request.CreateCategoryRequest) (resource.Category, error) {
	if req == nil {
		return resource.Category{}, apperrors.Validation("category payload is required")
	}

	req.Normalize()
	if err := req.Validate(); err != nil {
		return resource.Category{}, apperrors.Validation(err.Error())
	}

	category := req.ToModel()
	if err := s.repo.Create(ctx, category); err != nil {
		return resource.Category{}, err
	}

	return resource.Category{
		Code: category.Code,
		Name: category.Name,
	}, nil
}
