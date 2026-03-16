package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/go-banking-api/internal/domain/entity"
	"github.com/go-banking-api/internal/interface/http/dto"
	"github.com/go-banking-api/internal/interface/http/middleware"
	accountuc "github.com/go-banking-api/internal/usecase/account"
)

// AccountCreator defines the contract for account creation use case.
type AccountCreator interface {
	Execute(input accountuc.CreateAccountInput) (*accountuc.CreateAccountOutput, error)
}

// AccountGetter defines the contract for account retrieval use case.
type AccountGetter interface {
	GetByID(id string) (*entity.Account, error)
	GetAll() ([]*entity.Account, error)
}

// AccountUpdater defines the contract for account update use case.
type AccountUpdater interface {
	Execute(input accountuc.UpdateAccountInput) (*accountuc.UpdateAccountOutput, error)
}

// AccountDeleter defines the contract for account deletion use case.
type AccountDeleter interface {
	Execute(id string) error
}

type AccountUseCases struct {
	Create AccountCreator
	Get    AccountGetter
	Update AccountUpdater
	Delete AccountDeleter
}

type AccountHandler struct {
	uc AccountUseCases
}

func NewAccountHandler(uc AccountUseCases) *AccountHandler {
	return &AccountHandler{uc: uc}
}

func toAccountResponse(a *entity.Account) dto.AccountResponse {
	return dto.AccountResponse{
		ID:        a.ID,
		Name:      a.Name,
		Document:  a.Document,
		Balance:   a.Balance,
		CreatedAt: a.CreatedAt,
		UpdatedAt: a.UpdatedAt,
	}
}

// Create godoc
// @Summary     Create a new account
// @Tags        accounts
// @Accept      json
// @Produce     json
// @Param       request body dto.CreateAccountRequest true "Account data"
// @Success     201 {object} dto.AccountResponse
// @Failure     400 {object} middleware.ErrorResponse
// @Failure     409 {object} middleware.ErrorResponse
// @Router      /api/v1/accounts [post]
func (h *AccountHandler) Create(c *gin.Context) {
	var req dto.CreateAccountRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, middleware.ErrorResponse{Error: err.Error()})
		return
	}

	output, err := h.uc.Create.Execute(accountuc.CreateAccountInput{
		Name:     req.Name,
		Document: req.Document,
	})
	if err != nil {
		middleware.HandleError(c, err)
		return
	}

	c.JSON(http.StatusCreated, toAccountResponse(output.Account))
}

// GetAll godoc
// @Summary     List all accounts
// @Tags        accounts
// @Produce     json
// @Success     200 {array} dto.AccountResponse
// @Router      /api/v1/accounts [get]
func (h *AccountHandler) GetAll(c *gin.Context) {
	accounts, err := h.uc.Get.GetAll()
	if err != nil {
		middleware.HandleError(c, err)
		return
	}

	response := make([]dto.AccountResponse, 0, len(accounts))
	for _, a := range accounts {
		response = append(response, toAccountResponse(a))
	}

	c.JSON(http.StatusOK, response)
}

// GetByID godoc
// @Summary     Get account by ID
// @Tags        accounts
// @Produce     json
// @Param       id path string true "Account ID"
// @Success     200 {object} dto.AccountResponse
// @Failure     404 {object} middleware.ErrorResponse
// @Router      /api/v1/accounts/{id} [get]
func (h *AccountHandler) GetByID(c *gin.Context) {
	id := c.Param("id")
	account, err := h.uc.Get.GetByID(id)
	if err != nil {
		middleware.HandleError(c, err)
		return
	}

	c.JSON(http.StatusOK, toAccountResponse(account))
}

// Update godoc
// @Summary     Update an account
// @Tags        accounts
// @Accept      json
// @Produce     json
// @Param       id path string true "Account ID"
// @Param       request body dto.UpdateAccountRequest true "Account data"
// @Success     200 {object} dto.AccountResponse
// @Failure     400 {object} middleware.ErrorResponse
// @Failure     404 {object} middleware.ErrorResponse
// @Failure     409 {object} middleware.ErrorResponse
// @Router      /api/v1/accounts/{id} [put]
func (h *AccountHandler) Update(c *gin.Context) {
	id := c.Param("id")

	var req dto.UpdateAccountRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, middleware.ErrorResponse{Error: err.Error()})
		return
	}

	output, err := h.uc.Update.Execute(accountuc.UpdateAccountInput{
		ID:       id,
		Name:     req.Name,
		Document: req.Document,
	})
	if err != nil {
		middleware.HandleError(c, err)
		return
	}

	c.JSON(http.StatusOK, toAccountResponse(output.Account))
}

// Delete godoc
// @Summary     Delete an account
// @Tags        accounts
// @Produce     json
// @Param       id path string true "Account ID"
// @Success     204
// @Failure     404 {object} middleware.ErrorResponse
// @Failure     409 {object} middleware.ErrorResponse
// @Router      /api/v1/accounts/{id} [delete]
func (h *AccountHandler) Delete(c *gin.Context) {
	id := c.Param("id")

	if err := h.uc.Delete.Execute(id); err != nil {
		middleware.HandleError(c, err)
		return
	}

	c.Status(http.StatusNoContent)
}
