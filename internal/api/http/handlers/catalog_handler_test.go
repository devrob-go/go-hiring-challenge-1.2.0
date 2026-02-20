package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/mytheresa/go-hiring-challenge/internal/pkg/apperrors"
	"github.com/mytheresa/go-hiring-challenge/internal/request"
	"github.com/mytheresa/go-hiring-challenge/internal/resource"
	"github.com/shopspring/decimal"
)

type catalogServiceMock struct {
	listFn      func(ctx context.Context, req *request.CatalogListRequest) (resource.CatalogList, error)
	getByCodeFn func(ctx context.Context, code string) (resource.ProductDetail, error)
}

func (m *catalogServiceMock) List(ctx context.Context, req *request.CatalogListRequest) (resource.CatalogList, error) {
	if m.listFn == nil {
		return resource.CatalogList{}, nil
	}
	return m.listFn(ctx, req)
}

func (m *catalogServiceMock) GetByCode(ctx context.Context, code string) (resource.ProductDetail, error) {
	if m.getByCodeFn == nil {
		return resource.ProductDetail{}, nil
	}
	return m.getByCodeFn(ctx, code)
}

func TestCatalogHandlerList_DefaultParams(t *testing.T) {
	gin.SetMode(gin.TestMode)

	handler := NewCatalogHandler(&catalogServiceMock{
		listFn: func(_ context.Context, req *request.CatalogListRequest) (resource.CatalogList, error) {
			if req.Offset != 0 || req.Limit != 10 {
				t.Fatalf("unexpected request params: %+v", req)
			}
			return resource.CatalogList{Total: 0, Products: []resource.CatalogProduct{}}, nil
		},
	})

	router := gin.New()
	router.GET("/v1/catalog", handler.List)

	recorder := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/v1/catalog", nil)
	router.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", recorder.Code)
	}
}

func TestCatalogHandlerList_InvalidLimit(t *testing.T) {
	gin.SetMode(gin.TestMode)

	handler := NewCatalogHandler(&catalogServiceMock{})
	router := gin.New()
	router.GET("/v1/catalog", handler.List)

	recorder := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/v1/catalog?limit=101", nil)
	router.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", recorder.Code)
	}
}

func TestCatalogHandlerList_WithFilters(t *testing.T) {
	gin.SetMode(gin.TestMode)

	handler := NewCatalogHandler(&catalogServiceMock{
		listFn: func(_ context.Context, req *request.CatalogListRequest) (resource.CatalogList, error) {
			if req.Offset != 2 || req.Limit != 5 || req.Category != "CLOTHING" {
				t.Fatalf("unexpected request params: %+v", req)
			}
			if req.PriceLessThan == nil || req.PriceLessThan.StringFixed(2) != "12.00" {
				t.Fatalf("unexpected price filter: %+v", req.PriceLessThan)
			}
			return resource.CatalogList{Total: 1, Products: []resource.CatalogProduct{
				{Code: "PROD001", Price: "10.99", Category: resource.Category{Code: "CLOTHING", Name: "Clothing"}},
			}}, nil
		},
	})

	router := gin.New()
	router.GET("/v1/catalog", handler.List)

	recorder := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/v1/catalog?offset=2&limit=5&category=CLOTHING&price_lt=12.00", nil)
	router.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", recorder.Code)
	}

	var body map[string]any
	if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if int(body["total"].(float64)) != 1 {
		t.Fatalf("unexpected response body: %s", recorder.Body.String())
	}
}

func TestCatalogHandlerGetByCode_NotFound(t *testing.T) {
	gin.SetMode(gin.TestMode)

	handler := NewCatalogHandler(&catalogServiceMock{
		getByCodeFn: func(_ context.Context, code string) (resource.ProductDetail, error) {
			if code != "PROD404" {
				t.Fatalf("unexpected code: %s", code)
			}
			return resource.ProductDetail{}, apperrors.NotFound("product")
		},
	})

	router := gin.New()
	router.GET("/v1/catalog/:code", handler.GetByCode)

	recorder := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/v1/catalog/PROD404", nil)
	router.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", recorder.Code)
	}
	if recorder.Body.String() == "" {
		t.Fatal("expected response body")
	}
}

func TestCatalogHandlerGetByCode_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)

	handler := NewCatalogHandler(&catalogServiceMock{
		getByCodeFn: func(_ context.Context, code string) (resource.ProductDetail, error) {
			if code != "PROD001" {
				t.Fatalf("unexpected code: %s", code)
			}
			price := decimal.RequireFromString("10.99")
			return resource.ProductDetail{
				Code:  "PROD001",
				Price: price.StringFixed(2),
				Category: resource.Category{
					Code: "CLOTHING",
					Name: "Clothing",
				},
				Variants: []resource.Variant{
					{Name: "A", SKU: "SKU001A", Price: "10.99"},
				},
			}, nil
		},
	})

	router := gin.New()
	router.GET("/v1/catalog/:code", handler.GetByCode)

	recorder := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/v1/catalog/PROD001", nil)
	router.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", recorder.Code)
	}
}
