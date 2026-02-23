package services

import (
	"context"

	"github.com/mytheresa/go-hiring-challenge/internal/repository"
	"github.com/mytheresa/go-hiring-challenge/internal/request"
	"github.com/mytheresa/go-hiring-challenge/internal/resource"
)

type CatalogUseCase interface {
	List(ctx context.Context, req *request.CatalogListRequest) (resource.CatalogList, error)
	GetByCode(ctx context.Context, code string) (resource.ProductDetail, error)
}

type catalogService struct {
	repo repository.ProductsRepository
}

func NewCatalogService(repo repository.ProductsRepository) CatalogUseCase {
	return &catalogService{repo: repo}
}

func (s *catalogService) List(ctx context.Context, req *request.CatalogListRequest) (resource.CatalogList, error) {
	if req == nil {
		req = request.DefaultCatalogListRequest()
	}

	products, total, err := s.repo.List(ctx, repository.ProductsListParams{
		Offset:        req.Offset,
		Limit:         req.Limit,
		CategoryCode:  req.Category,
		PriceLessThan: req.PriceLessThan,
	})
	if err != nil {
		return resource.CatalogList{}, err
	}

	return resource.NewCatalogList(products, total), nil
}

func (s *catalogService) GetByCode(ctx context.Context, code string) (resource.ProductDetail, error) {
	product, err := s.repo.GetByCode(ctx, code)
	if err != nil {
		return resource.ProductDetail{}, err
	}

	for i := range product.Variants {
		if product.Variants[i].Price == nil {
			price := product.Price
			product.Variants[i].Price = &price
		}
	}

	return resource.NewProductDetail(product), nil
}
