package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/go-banking-api/internal/domain/entity"
	"github.com/go-banking-api/internal/interface/http/dto"
	"github.com/go-banking-api/internal/interface/http/middleware"
	transactionuc "github.com/go-banking-api/internal/usecase/transaction"
)

// TransactionCreator defines the contract for transaction creation use case.
type TransactionCreator interface {
	Execute(input transactionuc.CreateTransactionInput) (*transactionuc.CreateTransactionOutput, error)
}

// TransactionGetter defines the contract for transaction retrieval use case.
type TransactionGetter interface {
	GetByID(id string) (*entity.Transaction, error)
	GetByAccountID(accountID string) ([]*entity.Transaction, error)
}

type TransactionUseCases struct {
	Create TransactionCreator
	Get    TransactionGetter
}

type TransactionHandler struct {
	uc TransactionUseCases
}

func NewTransactionHandler(uc TransactionUseCases) *TransactionHandler {
	return &TransactionHandler{uc: uc}
}

func toTransactionResponse(tx *entity.Transaction) dto.TransactionResponse {
	return dto.TransactionResponse{
		ID:            tx.ID,
		FromAccountID: tx.FromAccountID,
		ToAccountID:   tx.ToAccountID,
		Amount:        tx.Amount,
		Type:          tx.Type,
		CreatedAt:     tx.CreatedAt,
	}
}

// Create godoc
// @Summary     Create a transaction
// @Tags        transactions
// @Accept      json
// @Produce     json
// @Param       request body dto.CreateTransactionRequest true "Transaction data"
// @Success     201 {object} dto.TransactionResponse
// @Failure     400 {object} middleware.ErrorResponse
// @Failure     404 {object} middleware.ErrorResponse
// @Failure     409 {object} middleware.ErrorResponse
// @Failure     422 {object} middleware.ErrorResponse
// @Router      /api/v1/transactions [post]
func (h *TransactionHandler) Create(c *gin.Context) {
	var req dto.CreateTransactionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, middleware.ErrorResponse{Error: err.Error()})
		return
	}

	output, err := h.uc.Create.Execute(transactionuc.CreateTransactionInput{
		FromAccountID: req.FromAccountID,
		ToAccountID:   req.ToAccountID,
		Amount:        req.Amount,
		Type:          req.Type,
	})
	if err != nil {
		middleware.HandleError(c, err)
		return
	}

	c.JSON(http.StatusCreated, toTransactionResponse(output.Transaction))
}

// GetByID godoc
// @Summary     Get transaction by ID
// @Tags        transactions
// @Produce     json
// @Param       id path string true "Transaction ID"
// @Success     200 {object} dto.TransactionResponse
// @Failure     404 {object} middleware.ErrorResponse
// @Router      /api/v1/transactions/{id} [get]
func (h *TransactionHandler) GetByID(c *gin.Context) {
	id := c.Param("id")

	tx, err := h.uc.Get.GetByID(id)
	if err != nil {
		middleware.HandleError(c, err)
		return
	}

	c.JSON(http.StatusOK, toTransactionResponse(tx))
}

// GetByAccountID godoc
// @Summary     List transactions by account
// @Tags        transactions
// @Produce     json
// @Param       account_id path string true "Account ID"
// @Success     200 {array} dto.TransactionResponse
// @Failure     404 {object} middleware.ErrorResponse
// @Router      /api/v1/transactions/account/{account_id} [get]
func (h *TransactionHandler) GetByAccountID(c *gin.Context) {
	accountID := c.Param("account_id")

	transactions, err := h.uc.Get.GetByAccountID(accountID)
	if err != nil {
		middleware.HandleError(c, err)
		return
	}

	response := make([]dto.TransactionResponse, 0, len(transactions))
	for _, tx := range transactions {
		response = append(response, toTransactionResponse(tx))
	}

	c.JSON(http.StatusOK, response)
}
