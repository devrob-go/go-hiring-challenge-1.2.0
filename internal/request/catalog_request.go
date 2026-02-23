package request

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"github.com/shopspring/decimal"
)

const (
	DefaultCatalogOffset = 0
	DefaultCatalogLimit  = 10
	MinCatalogLimit      = 1
	MaxCatalogLimit      = 100
)

type CatalogListRequest struct {
	Offset        int
	Limit         int
	Category      string
	PriceLessThan *decimal.Decimal
}

func DefaultCatalogListRequest() *CatalogListRequest {
	return &CatalogListRequest{
		Offset: DefaultCatalogOffset,
		Limit:  DefaultCatalogLimit,
	}
}

func ParseCatalogListRequest(values url.Values) (*CatalogListRequest, error) {
	req := DefaultCatalogListRequest()

	if raw := strings.TrimSpace(values.Get("offset")); raw != "" {
		offset, err := strconv.Atoi(raw)
		if err != nil || offset < 0 {
			return nil, fmt.Errorf("offset must be a non-negative integer")
		}
		req.Offset = offset
	}

	if raw := strings.TrimSpace(values.Get("limit")); raw != "" {
		limit, err := strconv.Atoi(raw)
		if err != nil || limit < MinCatalogLimit || limit > MaxCatalogLimit {
			return nil, fmt.Errorf("limit must be between %d and %d", MinCatalogLimit, MaxCatalogLimit)
		}
		req.Limit = limit
	}

	req.Category = strings.TrimSpace(values.Get("category"))

	if raw := strings.TrimSpace(values.Get("price_lt")); raw != "" {
		price, err := decimal.NewFromString(raw)
		if err != nil || price.IsNegative() {
			return nil, fmt.Errorf("price_lt must be a non-negative decimal")
		}
		req.PriceLessThan = &price
	}

	return req, nil
}
