package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/mytheresa/go-hiring-challenge/internal/api/http/helpers"
	"github.com/mytheresa/go-hiring-challenge/internal/request"
	"github.com/mytheresa/go-hiring-challenge/internal/services"
	"github.com/mytheresa/go-hiring-challenge/pkg/response"
)

type CategoriesHandler struct {
	service services.CategoriesUseCase
}

func NewCategoriesHandler(service services.CategoriesUseCase) *CategoriesHandler {
	return &CategoriesHandler{service: service}
}

func (h *CategoriesHandler) List(ctx *gin.Context) {
	categories, err := h.service.List(ctx.Request.Context())
	if err != nil {
		helpers.WriteServiceError(ctx, err, "")
		return
	}

	response.OK(ctx.Writer, categories)
}

func (h *CategoriesHandler) Create(ctx *gin.Context) {
	var req request.CreateCategoryRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.Error(ctx.Writer, http.StatusBadRequest, err.Error())
		return
	}

	category, err := h.service.Create(ctx.Request.Context(), &req)
	if err != nil {
		helpers.WriteServiceError(ctx, err, "")
		return
	}

	response.Created(ctx.Writer, category)
}
