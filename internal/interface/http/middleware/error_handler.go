package middleware

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	domainerrors "github.com/go-banking-api/internal/domain/errors"
)

type ErrorResponse struct {
	Error string `json:"error"`
}

func DomainErrorToHTTP(err error) (int, string) {
	switch {
	case errors.Is(err, domainerrors.ErrAccountNotFound),
		errors.Is(err, domainerrors.ErrTransactionNotFound):
		return http.StatusNotFound, err.Error()

	case errors.Is(err, domainerrors.ErrInsufficientBalance):
		return http.StatusUnprocessableEntity, err.Error()

	case errors.Is(err, domainerrors.ErrAccountHasTransactions),
		errors.Is(err, domainerrors.ErrDuplicateDocument),
		errors.Is(err, domainerrors.ErrSameAccount):
		return http.StatusConflict, err.Error()

	case errors.Is(err, domainerrors.ErrInvalidAmount),
		errors.Is(err, domainerrors.ErrFromAccountRequired),
		errors.Is(err, domainerrors.ErrToAccountRequired):
		return http.StatusBadRequest, err.Error()

	default:
		return http.StatusInternalServerError, "internal server error"
	}
}

func HandleError(c *gin.Context, err error) {
	status, message := DomainErrorToHTTP(err)
	c.JSON(status, ErrorResponse{Error: message})
}
