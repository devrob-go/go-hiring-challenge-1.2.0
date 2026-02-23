package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/mytheresa/go-hiring-challenge/config"
)

type IndexHandler struct {
	cfg *config.Config
}

func NewIndexHandler(cfg *config.Config) *IndexHandler {
	return &IndexHandler{cfg: cfg}
}

func (h *IndexHandler) Health(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{
		"status":  "ok",
		"service": h.cfg.App.Name,
		"version": h.cfg.App.Version,
	})
}
