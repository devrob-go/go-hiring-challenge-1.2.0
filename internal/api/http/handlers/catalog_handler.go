package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/mytheresa/go-hiring-challenge/internal/api/http/helpers"
	"github.com/mytheresa/go-hiring-challenge/internal/request"
	"github.com/mytheresa/go-hiring-challenge/internal/services"
	"github.com/mytheresa/go-hiring-challenge/pkg/response"
)

type CatalogHandler struct {
	service services.CatalogUseCase
}

func NewCatalogHandler(service services.CatalogUseCase) *CatalogHandler {
	return &CatalogHandler{service: service}
}

func (h *CatalogHandler) List(ctx *gin.Context) {
	req, err := request.ParseCatalogListRequest(ctx.Request.URL.Query())
	if err != nil {
		response.Error(ctx.Writer, http.StatusBadRequest, err.Error())
		return
	}

	result, err := h.service.List(ctx.Request.Context(), req)
	if err != nil {
		helpers.WriteServiceError(ctx, err, "")
		return
	}

	response.OK(ctx.Writer, result)
}

func (h *CatalogHandler) GetByCode(ctx *gin.Context) {
	product, err := h.service.GetByCode(ctx.Request.Context(), ctx.Param("code"))
	if err != nil {
		helpers.WriteServiceError(ctx, err, "product not found")
		return
	}

	response.OK(ctx.Writer, product)
}
