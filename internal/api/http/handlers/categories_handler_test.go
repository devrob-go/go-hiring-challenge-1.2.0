package handlers

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/mytheresa/go-hiring-challenge/internal/pkg/apperrors"
	"github.com/mytheresa/go-hiring-challenge/internal/request"
	"github.com/mytheresa/go-hiring-challenge/internal/resource"
)

type categoriesServiceMock struct {
	listFn   func(ctx context.Context) (resource.CategoriesList, error)
	createFn func(ctx context.Context, req *request.CreateCategoryRequest) (resource.Category, error)
}

func (m *categoriesServiceMock) List(ctx context.Context) (resource.CategoriesList, error) {
	if m.listFn == nil {
		return resource.CategoriesList{}, nil
	}
	return m.listFn(ctx)
}

func (m *categoriesServiceMock) Create(ctx context.Context, req *request.CreateCategoryRequest) (resource.Category, error) {
	if m.createFn == nil {
		return resource.Category{}, nil
	}
	return m.createFn(ctx, req)
}

func TestCategoriesHandlerList(t *testing.T) {
	gin.SetMode(gin.TestMode)

	handler := NewCategoriesHandler(&categoriesServiceMock{
		listFn: func(_ context.Context) (resource.CategoriesList, error) {
			return resource.CategoriesList{
				Categories: []resource.Category{{Code: "CLOTHING", Name: "Clothing"}},
			}, nil
		},
	})

	router := gin.New()
	router.GET("/v1/categories", handler.List)

	recorder := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/v1/categories", nil)
	router.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", recorder.Code)
	}
}

func TestCategoriesHandlerCreate_BadJSON(t *testing.T) {
	gin.SetMode(gin.TestMode)

	handler := NewCategoriesHandler(&categoriesServiceMock{})
	router := gin.New()
	router.POST("/v1/categories", handler.Create)

	recorder := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/v1/categories", bytes.NewBufferString(`{"code":`))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", recorder.Code)
	}
}

func TestCategoriesHandlerCreate_ValidationError(t *testing.T) {
	gin.SetMode(gin.TestMode)

	handler := NewCategoriesHandler(&categoriesServiceMock{
		createFn: func(_ context.Context, req *request.CreateCategoryRequest) (resource.Category, error) {
			if req.Code != "" {
				t.Fatalf("expected empty code")
			}
			return resource.Category{}, apperrors.Validation("code is required")
		},
	})
	router := gin.New()
	router.POST("/v1/categories", handler.Create)

	recorder := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/v1/categories", bytes.NewBufferString(`{"name":"Shoes"}`))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", recorder.Code)
	}
}

func TestCategoriesHandlerCreate_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)

	handler := NewCategoriesHandler(&categoriesServiceMock{
		createFn: func(_ context.Context, req *request.CreateCategoryRequest) (resource.Category, error) {
			if req.Code != "SHOES" || req.Name != "Shoes" {
				t.Fatalf("unexpected request payload: %+v", req)
			}
			return resource.Category{Code: "SHOES", Name: "Shoes"}, nil
		},
	})
	router := gin.New()
	router.POST("/v1/categories", handler.Create)

	recorder := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/v1/categories", bytes.NewBufferString(`{"code":"SHOES","name":"Shoes"}`))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d", recorder.Code)
	}
}
