package request

import (
	"net/url"
	"testing"
)

func TestParseCatalogListRequest_Defaults(t *testing.T) {
	req, err := ParseCatalogListRequest(url.Values{})
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	if req.Offset != DefaultCatalogOffset {
		t.Fatalf("expected default offset %d, got %d", DefaultCatalogOffset, req.Offset)
	}
	if req.Limit != DefaultCatalogLimit {
		t.Fatalf("expected default limit %d, got %d", DefaultCatalogLimit, req.Limit)
	}
	if req.PriceLessThan != nil {
		t.Fatal("expected nil price filter")
	}
}

func TestParseCatalogListRequest_ParsesFilters(t *testing.T) {
	values := url.Values{
		"offset":   []string{"5"},
		"limit":    []string{"20"},
		"category": []string{"clothing"},
		"price_lt": []string{"19.99"},
	}

	req, err := ParseCatalogListRequest(values)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	if req.Offset != 5 {
		t.Fatalf("expected offset 5, got %d", req.Offset)
	}
	if req.Limit != 20 {
		t.Fatalf("expected limit 20, got %d", req.Limit)
	}
	if req.Category != "clothing" {
		t.Fatalf("expected category clothing, got %s", req.Category)
	}
	if req.PriceLessThan == nil || req.PriceLessThan.StringFixed(2) != "19.99" {
		t.Fatalf("unexpected price filter: %+v", req.PriceLessThan)
	}
}

func TestParseCatalogListRequest_InvalidOffset(t *testing.T) {
	_, err := ParseCatalogListRequest(url.Values{"offset": []string{"-1"}})
	if err == nil {
		t.Fatal("expected error for invalid offset")
	}
}

func TestParseCatalogListRequest_InvalidLimit(t *testing.T) {
	_, err := ParseCatalogListRequest(url.Values{"limit": []string{"101"}})
	if err == nil {
		t.Fatal("expected error for invalid limit")
	}
}

func TestParseCatalogListRequest_InvalidPrice(t *testing.T) {
	_, err := ParseCatalogListRequest(url.Values{"price_lt": []string{"abc"}})
	if err == nil {
		t.Fatal("expected error for invalid price")
	}
}
