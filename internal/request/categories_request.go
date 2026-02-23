package request

import (
	"strings"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/mytheresa/go-hiring-challenge/internal/models"
)

type CreateCategoryRequest struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

func (r *CreateCategoryRequest) Normalize() {
	if r == nil {
		return
	}

	r.Code = strings.TrimSpace(r.Code)
	r.Name = strings.TrimSpace(r.Name)
}

func (r *CreateCategoryRequest) Validate() error {
	if r == nil {
		return validation.Errors{
			"category": validation.NewError("validation_required", "category payload is required"),
		}
	}

	return validation.ValidateStruct(r,
		validation.Field(&r.Code, validation.Required.Error("code is required")),
		validation.Field(&r.Name, validation.Required.Error("name is required")),
	)
}

func (r *CreateCategoryRequest) ToModel() *models.Category {
	if r == nil {
		return &models.Category{}
	}

	return &models.Category{
		Code: r.Code,
		Name: r.Name,
	}
}
