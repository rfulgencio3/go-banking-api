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
	accountuc "github.com/go-banking-api/internal/usecase/account"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// --- Mocks de Use Case ---

type mockAccountCreator struct{ mock.Mock }

func (m *mockAccountCreator) Execute(input accountuc.CreateAccountInput) (*accountuc.CreateAccountOutput, error) {
	args := m.Called(input)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*accountuc.CreateAccountOutput), args.Error(1)
}

type mockAccountGetter struct{ mock.Mock }

func (m *mockAccountGetter) GetByID(id string) (*entity.Account, error) {
	args := m.Called(id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.Account), args.Error(1)
}

func (m *mockAccountGetter) GetAll() ([]*entity.Account, error) {
	args := m.Called()
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*entity.Account), args.Error(1)
}

type mockAccountUpdater struct{ mock.Mock }

func (m *mockAccountUpdater) Execute(input accountuc.UpdateAccountInput) (*accountuc.UpdateAccountOutput, error) {
	args := m.Called(input)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*accountuc.UpdateAccountOutput), args.Error(1)
}

type mockAccountDeleter struct{ mock.Mock }

func (m *mockAccountDeleter) Execute(id string) error {
	args := m.Called(id)
	return args.Error(0)
}

// --- Helper ---

func setupAccountRouter(h *handler.AccountHandler) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.POST("/api/v1/accounts", h.Create)
	r.GET("/api/v1/accounts", h.GetAll)
	r.GET("/api/v1/accounts/:id", h.GetByID)
	r.PUT("/api/v1/accounts/:id", h.Update)
	r.DELETE("/api/v1/accounts/:id", h.Delete)
	return r
}

// --- Tests ---

func TestAccountHandler_Create_Success(t *testing.T) {
	creator := new(mockAccountCreator)
	getter := new(mockAccountGetter)
	updater := new(mockAccountUpdater)
	deleter := new(mockAccountDeleter)

	now := time.Now()
	account := &entity.Account{ID: "uuid-1", Name: "João", Document: "123", Balance: 0, CreatedAt: now, UpdatedAt: now}
	creator.On("Execute", accountuc.CreateAccountInput{Name: "João", Document: "123"}).
		Return(&accountuc.CreateAccountOutput{Account: account}, nil)

	h := handler.NewAccountHandler(handler.AccountUseCases{Create: creator, Get: getter, Update: updater, Delete: deleter})
	r := setupAccountRouter(h)

	body, _ := json.Marshal(map[string]string{"name": "João", "document": "123"})
	req, _ := http.NewRequest(http.MethodPost, "/api/v1/accounts", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	r.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusCreated, rec.Code)
	creator.AssertExpectations(t)
}

func TestAccountHandler_Create_DuplicateDocument(t *testing.T) {
	creator := new(mockAccountCreator)
	getter := new(mockAccountGetter)
	updater := new(mockAccountUpdater)
	deleter := new(mockAccountDeleter)

	creator.On("Execute", accountuc.CreateAccountInput{Name: "João", Document: "123"}).
		Return(nil, domainerrors.ErrDuplicateDocument)

	h := handler.NewAccountHandler(handler.AccountUseCases{Create: creator, Get: getter, Update: updater, Delete: deleter})
	r := setupAccountRouter(h)

	body, _ := json.Marshal(map[string]string{"name": "João", "document": "123"})
	req, _ := http.NewRequest(http.MethodPost, "/api/v1/accounts", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	r.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusConflict, rec.Code)
}

func TestAccountHandler_GetByID_NotFound(t *testing.T) {
	creator := new(mockAccountCreator)
	getter := new(mockAccountGetter)
	updater := new(mockAccountUpdater)
	deleter := new(mockAccountDeleter)

	getter.On("GetByID", "missing-id").Return(nil, domainerrors.ErrAccountNotFound)

	h := handler.NewAccountHandler(handler.AccountUseCases{Create: creator, Get: getter, Update: updater, Delete: deleter})
	r := setupAccountRouter(h)

	req, _ := http.NewRequest(http.MethodGet, "/api/v1/accounts/missing-id", nil)
	rec := httptest.NewRecorder()

	r.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusNotFound, rec.Code)
}

func TestAccountHandler_GetAll_Success(t *testing.T) {
	creator := new(mockAccountCreator)
	getter := new(mockAccountGetter)
	updater := new(mockAccountUpdater)
	deleter := new(mockAccountDeleter)

	accounts := []*entity.Account{
		{ID: "id-1", Name: "Alice", Document: "111"},
		{ID: "id-2", Name: "Bob", Document: "222"},
	}
	getter.On("GetAll").Return(accounts, nil)

	h := handler.NewAccountHandler(handler.AccountUseCases{Create: creator, Get: getter, Update: updater, Delete: deleter})
	r := setupAccountRouter(h)

	req, _ := http.NewRequest(http.MethodGet, "/api/v1/accounts", nil)
	rec := httptest.NewRecorder()

	r.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)

	var response []map[string]interface{}
	err := json.Unmarshal(rec.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Len(t, response, 2)
}

func TestAccountHandler_Delete_HasTransactions(t *testing.T) {
	creator := new(mockAccountCreator)
	getter := new(mockAccountGetter)
	updater := new(mockAccountUpdater)
	deleter := new(mockAccountDeleter)

	deleter.On("Execute", "id-with-tx").Return(domainerrors.ErrAccountHasTransactions)

	h := handler.NewAccountHandler(handler.AccountUseCases{Create: creator, Get: getter, Update: updater, Delete: deleter})
	r := setupAccountRouter(h)

	req, _ := http.NewRequest(http.MethodDelete, "/api/v1/accounts/id-with-tx", nil)
	rec := httptest.NewRecorder()

	r.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusConflict, rec.Code)
}

func TestAccountHandler_Delete_Success(t *testing.T) {
	creator := new(mockAccountCreator)
	getter := new(mockAccountGetter)
	updater := new(mockAccountUpdater)
	deleter := new(mockAccountDeleter)

	deleter.On("Execute", "id-1").Return(nil)

	h := handler.NewAccountHandler(handler.AccountUseCases{Create: creator, Get: getter, Update: updater, Delete: deleter})
	r := setupAccountRouter(h)

	req, _ := http.NewRequest(http.MethodDelete, "/api/v1/accounts/id-1", nil)
	rec := httptest.NewRecorder()

	r.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusNoContent, rec.Code)
}
