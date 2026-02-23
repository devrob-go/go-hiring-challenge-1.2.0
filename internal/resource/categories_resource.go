package resource

import "github.com/mytheresa/go-hiring-challenge/internal/models"

type CategoriesList struct {
	Categories []Category `json:"categories"`
}

func NewCategoriesList(categories []models.Category) CategoriesList {
	items := make([]Category, len(categories))
	for i, cat := range categories {
		items[i] = Category{
			Code: cat.Code,
			Name: cat.Name,
		}
	}

	return CategoriesList{Categories: items}
}
