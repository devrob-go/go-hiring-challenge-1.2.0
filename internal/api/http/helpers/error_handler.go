package helpers

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/mytheresa/go-hiring-challenge/internal/pkg/apperrors"
	"github.com/mytheresa/go-hiring-challenge/pkg/response"
)

func WriteServiceError(ctx *gin.Context, err error, notFoundMessage string) {
	switch {
	case errors.Is(err, apperrors.ErrValidation):
		response.Error(ctx.Writer, http.StatusBadRequest, err.Error())
	case errors.Is(err, apperrors.ErrNotFound):
		message := "resource not found"
		if notFoundMessage != "" {
			message = notFoundMessage
		}
		response.Error(ctx.Writer, http.StatusNotFound, message)
	default:
		response.Error(ctx.Writer, http.StatusInternalServerError, "internal server error")
	}
}
