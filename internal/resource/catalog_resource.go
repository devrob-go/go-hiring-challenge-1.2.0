package resource

import "github.com/mytheresa/go-hiring-challenge/internal/models"

type Category struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

type CatalogProduct struct {
	Code     string   `json:"code"`
	Price    string   `json:"price"`
	Category Category `json:"category"`
}

type CatalogList struct {
	Products []CatalogProduct `json:"products"`
	Total    int64            `json:"total"`
}

type Variant struct {
	Name  string `json:"name"`
	SKU   string `json:"sku"`
	Price string `json:"price"`
}

type ProductDetail struct {
	Code     string    `json:"code"`
	Price    string    `json:"price"`
	Category Category  `json:"category"`
	Variants []Variant `json:"variants"`
}

func NewCatalogList(products []models.Product, total int64) CatalogList {
	items := make([]CatalogProduct, len(products))
	for i, p := range products {
		items[i] = CatalogProduct{
			Code:  p.Code,
			Price: p.Price.StringFixed(2),
		}
		if p.Category != nil {
			items[i].Category = Category{
				Code: p.Category.Code,
				Name: p.Category.Name,
			}
		}
	}

	return CatalogList{
		Products: items,
		Total:    total,
	}
}

func NewProductDetail(product *models.Product) ProductDetail {
	variants := make([]Variant, len(product.Variants))
	for i, v := range product.Variants {
		price := "0.00"
		if v.Price != nil {
			price = v.Price.StringFixed(2)
		}
		variants[i] = Variant{
			Name:  v.Name,
			SKU:   v.SKU,
			Price: price,
		}
	}

	resource := ProductDetail{
		Code:     product.Code,
		Price:    product.Price.StringFixed(2),
		Variants: variants,
	}
	if product.Category != nil {
		resource.Category = Category{
			Code: product.Category.Code,
			Name: product.Category.Name,
		}
	}

	return resource
}
