package usecase_test

import (
	"testing"

	domainerrors "github.com/go-banking-api/internal/domain/errors"
	"github.com/go-banking-api/internal/domain/entity"
	accountuc "github.com/go-banking-api/internal/usecase/account"
	repomock "github.com/go-banking-api/tests/mock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestCreateAccount_Success(t *testing.T) {
	accountRepo := new(repomock.AccountRepositoryMock)
	uc := accountuc.NewCreateAccountUseCase(accountRepo)

	accountRepo.On("FindByDocument", "123.456.789-00").Return(nil, domainerrors.ErrAccountNotFound)
	accountRepo.On("Create", mock.AnythingOfType("*entity.Account")).Return(nil)

	output, err := uc.Execute(accountuc.CreateAccountInput{
		Name:     "João Silva",
		Document: "123.456.789-00",
	})

	assert.NoError(t, err)
	assert.NotNil(t, output)
	assert.Equal(t, "João Silva", output.Account.Name)
	assert.Equal(t, "123.456.789-00", output.Account.Document)
	assert.Equal(t, 0.0, output.Account.Balance)
	accountRepo.AssertExpectations(t)
}

func TestCreateAccount_DuplicateDocument(t *testing.T) {
	accountRepo := new(repomock.AccountRepositoryMock)
	uc := accountuc.NewCreateAccountUseCase(accountRepo)

	existing := &entity.Account{ID: "existing-id", Document: "123.456.789-00"}
	accountRepo.On("FindByDocument", "123.456.789-00").Return(existing, nil)

	_, err := uc.Execute(accountuc.CreateAccountInput{
		Name:     "Outro Nome",
		Document: "123.456.789-00",
	})

	assert.ErrorIs(t, err, domainerrors.ErrDuplicateDocument)
	accountRepo.AssertExpectations(t)
}

func TestGetAccount_NotFound(t *testing.T) {
	accountRepo := new(repomock.AccountRepositoryMock)
	uc := accountuc.NewGetAccountUseCase(accountRepo)

	accountRepo.On("FindByID", "non-existent").Return(nil, domainerrors.ErrAccountNotFound)

	_, err := uc.GetByID("non-existent")
	assert.ErrorIs(t, err, domainerrors.ErrAccountNotFound)
	accountRepo.AssertExpectations(t)
}

func TestGetAccount_Success(t *testing.T) {
	accountRepo := new(repomock.AccountRepositoryMock)
	uc := accountuc.NewGetAccountUseCase(accountRepo)

	expected := &entity.Account{ID: "abc-123", Name: "Maria", Balance: 500.0}
	accountRepo.On("FindByID", "abc-123").Return(expected, nil)

	result, err := uc.GetByID("abc-123")
	assert.NoError(t, err)
	assert.Equal(t, expected, result)
	accountRepo.AssertExpectations(t)
}

func TestUpdateAccount_DuplicateDocument(t *testing.T) {
	accountRepo := new(repomock.AccountRepositoryMock)
	uc := accountuc.NewUpdateAccountUseCase(accountRepo)

	current := &entity.Account{ID: "id-1", Document: "111.111.111-11"}
	other := &entity.Account{ID: "id-2", Document: "222.222.222-22"}

	accountRepo.On("FindByID", "id-1").Return(current, nil)
	accountRepo.On("FindByDocument", "222.222.222-22").Return(other, nil)

	_, err := uc.Execute(accountuc.UpdateAccountInput{
		ID:       "id-1",
		Name:     "Novo Nome",
		Document: "222.222.222-22",
	})

	assert.ErrorIs(t, err, domainerrors.ErrDuplicateDocument)
	accountRepo.AssertExpectations(t)
}

func TestDeleteAccount_HasTransactions(t *testing.T) {
	accountRepo := new(repomock.AccountRepositoryMock)
	txRepo := new(repomock.TransactionRepositoryMock)
	uc := accountuc.NewDeleteAccountUseCase(accountRepo, txRepo)

	accountRepo.On("FindByID", "id-1").Return(&entity.Account{ID: "id-1"}, nil)
	txRepo.On("HasTransactions", "id-1").Return(true, nil)

	err := uc.Execute("id-1")
	assert.ErrorIs(t, err, domainerrors.ErrAccountHasTransactions)
	accountRepo.AssertExpectations(t)
	txRepo.AssertExpectations(t)
}

func TestDeleteAccount_Success(t *testing.T) {
	accountRepo := new(repomock.AccountRepositoryMock)
	txRepo := new(repomock.TransactionRepositoryMock)
	uc := accountuc.NewDeleteAccountUseCase(accountRepo, txRepo)

	accountRepo.On("FindByID", "id-1").Return(&entity.Account{ID: "id-1"}, nil)
	txRepo.On("HasTransactions", "id-1").Return(false, nil)
	accountRepo.On("Delete", "id-1").Return(nil)

	err := uc.Execute("id-1")
	assert.NoError(t, err)
	accountRepo.AssertExpectations(t)
	txRepo.AssertExpectations(t)
}
