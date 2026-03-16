package handler_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	domainerrors "github.com/go-banking-api/internal/domain/errors"
	"github.com/go-banking-api/internal/domain/entity"
	"github.com/go-banking-api/internal/interface/http/handler"
	transactionuc "github.com/go-banking-api/internal/usecase/transaction"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// --- Mocks de Use Case ---

type mockTransactionCreator struct{ mock.Mock }

func (m *mockTransactionCreator) Execute(input transactionuc.CreateTransactionInput) (*transactionuc.CreateTransactionOutput, error) {
	args := m.Called(input)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*transactionuc.CreateTransactionOutput), args.Error(1)
}

type mockTransactionGetter struct{ mock.Mock }

func (m *mockTransactionGetter) GetByID(id string) (*entity.Transaction, error) {
	args := m.Called(id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.Transaction), args.Error(1)
}

func (m *mockTransactionGetter) GetByAccountID(accountID string) ([]*entity.Transaction, error) {
	args := m.Called(accountID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*entity.Transaction), args.Error(1)
}

// --- Helper ---

func ptrStr(s string) *string { return &s }

func setupTransactionRouter(h *handler.TransactionHandler) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.POST("/api/v1/transactions", h.Create)
	r.GET("/api/v1/transactions/:id", h.GetByID)
	r.GET("/api/v1/transactions/account/:account_id", h.GetByAccountID)
	return r
}

// --- Tests ---

func TestTransactionHandler_Create_Deposit_Success(t *testing.T) {
	creator := new(mockTransactionCreator)
	getter := new(mockTransactionGetter)

	toID := "to-id"
	tx := &entity.Transaction{
		ID:          "tx-1",
		ToAccountID: &toID,
		Amount:      500.0,
		Type:        entity.TransactionTypeDeposit,
		CreatedAt:   time.Now(),
	}

	expectedInput := transactionuc.CreateTransactionInput{
		ToAccountID: ptrStr("to-id"),
		Amount:      500.0,
		Type:        entity.TransactionTypeDeposit,
	}
	creator.On("Execute", expectedInput).Return(&transactionuc.CreateTransactionOutput{Transaction: tx}, nil)

	h := handler.NewTransactionHandler(handler.TransactionUseCases{Create: creator, Get: getter})
	r := setupTransactionRouter(h)

	body, _ := json.Marshal(map[string]interface{}{
		"to_account_id": "to-id",
		"amount":        500.0,
		"type":          "DEPOSIT",
	})
	req, _ := http.NewRequest(http.MethodPost, "/api/v1/transactions", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	r.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusCreated, rec.Code)
	creator.AssertExpectations(t)
}

func TestTransactionHandler_Create_InsufficientBalance(t *testing.T) {
	creator := new(mockTransactionCreator)
	getter := new(mockTransactionGetter)

	expectedInput := transactionuc.CreateTransactionInput{
		FromAccountID: ptrStr("from-id"),
		ToAccountID:   ptrStr("to-id"),
		Amount:        9999.0,
		Type:          entity.TransactionTypeTransfer,
	}
	creator.On("Execute", expectedInput).Return(nil, domainerrors.ErrInsufficientBalance)

	h := handler.NewTransactionHandler(handler.TransactionUseCases{Create: creator, Get: getter})
	r := setupTransactionRouter(h)

	body, _ := json.Marshal(map[string]interface{}{
		"from_account_id": "from-id",
		"to_account_id":   "to-id",
		"amount":          9999.0,
		"type":            "TRANSFER",
	})
	req, _ := http.NewRequest(http.MethodPost, "/api/v1/transactions", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	r.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusUnprocessableEntity, rec.Code)
}

func TestTransactionHandler_GetByID_NotFound(t *testing.T) {
	creator := new(mockTransactionCreator)
	getter := new(mockTransactionGetter)

	getter.On("GetByID", "missing-tx").Return(nil, domainerrors.ErrTransactionNotFound)

	h := handler.NewTransactionHandler(handler.TransactionUseCases{Create: creator, Get: getter})
	r := setupTransactionRouter(h)

	req, _ := http.NewRequest(http.MethodGet, "/api/v1/transactions/missing-tx", nil)
	rec := httptest.NewRecorder()

	r.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusNotFound, rec.Code)
}

func TestTransactionHandler_GetByAccountID_Success(t *testing.T) {
	creator := new(mockTransactionCreator)
	getter := new(mockTransactionGetter)

	fromID := "acc-1"
	txs := []*entity.Transaction{
		{ID: "tx-1", FromAccountID: &fromID, Amount: 100, Type: entity.TransactionTypeWithdraw, CreatedAt: time.Now()},
	}
	getter.On("GetByAccountID", "acc-1").Return(txs, nil)

	h := handler.NewTransactionHandler(handler.TransactionUseCases{Create: creator, Get: getter})
	r := setupTransactionRouter(h)

	req, _ := http.NewRequest(http.MethodGet, "/api/v1/transactions/account/acc-1", nil)
	rec := httptest.NewRecorder()

	r.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	var result []map[string]interface{}
	json.Unmarshal(rec.Body.Bytes(), &result)
	assert.Len(t, result, 1)
}

func TestTransactionHandler_Create_InvalidBody(t *testing.T) {
	creator := new(mockTransactionCreator)
	getter := new(mockTransactionGetter)

	h := handler.NewTransactionHandler(handler.TransactionUseCases{Create: creator, Get: getter})
	r := setupTransactionRouter(h)

	req, _ := http.NewRequest(http.MethodPost, "/api/v1/transactions", bytes.NewBufferString("invalid json"))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	r.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
}
