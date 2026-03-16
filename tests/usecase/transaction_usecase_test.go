package usecase_test

import (
	"testing"

	domainerrors "github.com/go-banking-api/internal/domain/errors"
	"github.com/go-banking-api/internal/domain/entity"
	transactionuc "github.com/go-banking-api/internal/usecase/transaction"
	repomock "github.com/go-banking-api/tests/mock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func strPtr(s string) *string { return &s }

func TestCreateTransaction_Transfer_Success(t *testing.T) {
	accountRepo := new(repomock.AccountRepositoryMock)
	txRepo := new(repomock.TransactionRepositoryMock)
	uc := transactionuc.NewCreateTransactionUseCase(accountRepo, txRepo)

	fromAccount := &entity.Account{ID: "from-id", Balance: 1000.0}
	toAccount := &entity.Account{ID: "to-id", Balance: 200.0}

	accountRepo.On("FindByID", "from-id").Return(fromAccount, nil)
	accountRepo.On("FindByID", "to-id").Return(toAccount, nil)
	accountRepo.On("Update", fromAccount).Return(nil)
	accountRepo.On("Update", toAccount).Return(nil)
	txRepo.On("Create", mock.AnythingOfType("*entity.Transaction")).Return(nil)

	output, err := uc.Execute(transactionuc.CreateTransactionInput{
		FromAccountID: strPtr("from-id"),
		ToAccountID:   strPtr("to-id"),
		Amount:        300.0,
		Type:          entity.TransactionTypeTransfer,
	})

	assert.NoError(t, err)
	assert.NotNil(t, output)
	assert.Equal(t, entity.TransactionTypeTransfer, output.Transaction.Type)
	assert.Equal(t, 700.0, fromAccount.Balance)
	assert.Equal(t, 500.0, toAccount.Balance)
	accountRepo.AssertExpectations(t)
	txRepo.AssertExpectations(t)
}

func TestCreateTransaction_Transfer_InsufficientBalance(t *testing.T) {
	accountRepo := new(repomock.AccountRepositoryMock)
	txRepo := new(repomock.TransactionRepositoryMock)
	uc := transactionuc.NewCreateTransactionUseCase(accountRepo, txRepo)

	fromAccount := &entity.Account{ID: "from-id", Balance: 100.0}
	toAccount := &entity.Account{ID: "to-id", Balance: 0.0}

	accountRepo.On("FindByID", "from-id").Return(fromAccount, nil)
	accountRepo.On("FindByID", "to-id").Return(toAccount, nil)

	_, err := uc.Execute(transactionuc.CreateTransactionInput{
		FromAccountID: strPtr("from-id"),
		ToAccountID:   strPtr("to-id"),
		Amount:        500.0,
		Type:          entity.TransactionTypeTransfer,
	})

	assert.ErrorIs(t, err, domainerrors.ErrInsufficientBalance)
}

func TestCreateTransaction_Transfer_AccountNotFound(t *testing.T) {
	accountRepo := new(repomock.AccountRepositoryMock)
	txRepo := new(repomock.TransactionRepositoryMock)
	uc := transactionuc.NewCreateTransactionUseCase(accountRepo, txRepo)

	accountRepo.On("FindByID", "from-id").Return(nil, domainerrors.ErrAccountNotFound)

	_, err := uc.Execute(transactionuc.CreateTransactionInput{
		FromAccountID: strPtr("from-id"),
		ToAccountID:   strPtr("to-id"),
		Amount:        100.0,
		Type:          entity.TransactionTypeTransfer,
	})

	assert.ErrorIs(t, err, domainerrors.ErrAccountNotFound)
}

func TestCreateTransaction_Transfer_SameAccount(t *testing.T) {
	accountRepo := new(repomock.AccountRepositoryMock)
	txRepo := new(repomock.TransactionRepositoryMock)
	uc := transactionuc.NewCreateTransactionUseCase(accountRepo, txRepo)

	_, err := uc.Execute(transactionuc.CreateTransactionInput{
		FromAccountID: strPtr("same-id"),
		ToAccountID:   strPtr("same-id"),
		Amount:        100.0,
		Type:          entity.TransactionTypeTransfer,
	})

	assert.ErrorIs(t, err, domainerrors.ErrSameAccount)
}

func TestCreateTransaction_Deposit_Success(t *testing.T) {
	accountRepo := new(repomock.AccountRepositoryMock)
	txRepo := new(repomock.TransactionRepositoryMock)
	uc := transactionuc.NewCreateTransactionUseCase(accountRepo, txRepo)

	toAccount := &entity.Account{ID: "to-id", Balance: 0.0}
	accountRepo.On("FindByID", "to-id").Return(toAccount, nil)
	accountRepo.On("Update", toAccount).Return(nil)
	txRepo.On("Create", mock.AnythingOfType("*entity.Transaction")).Return(nil)

	output, err := uc.Execute(transactionuc.CreateTransactionInput{
		ToAccountID: strPtr("to-id"),
		Amount:      500.0,
		Type:        entity.TransactionTypeDeposit,
	})

	assert.NoError(t, err)
	assert.Equal(t, entity.TransactionTypeDeposit, output.Transaction.Type)
	assert.Equal(t, 500.0, toAccount.Balance)
}

func TestCreateTransaction_Withdraw_Success(t *testing.T) {
	accountRepo := new(repomock.AccountRepositoryMock)
	txRepo := new(repomock.TransactionRepositoryMock)
	uc := transactionuc.NewCreateTransactionUseCase(accountRepo, txRepo)

	fromAccount := &entity.Account{ID: "from-id", Balance: 1000.0}
	accountRepo.On("FindByID", "from-id").Return(fromAccount, nil)
	accountRepo.On("Update", fromAccount).Return(nil)
	txRepo.On("Create", mock.AnythingOfType("*entity.Transaction")).Return(nil)

	output, err := uc.Execute(transactionuc.CreateTransactionInput{
		FromAccountID: strPtr("from-id"),
		Amount:        200.0,
		Type:          entity.TransactionTypeWithdraw,
	})

	assert.NoError(t, err)
	assert.Equal(t, entity.TransactionTypeWithdraw, output.Transaction.Type)
	assert.Equal(t, 800.0, fromAccount.Balance)
}

func TestCreateTransaction_Withdraw_InsufficientBalance(t *testing.T) {
	accountRepo := new(repomock.AccountRepositoryMock)
	txRepo := new(repomock.TransactionRepositoryMock)
	uc := transactionuc.NewCreateTransactionUseCase(accountRepo, txRepo)

	fromAccount := &entity.Account{ID: "from-id", Balance: 50.0}
	accountRepo.On("FindByID", "from-id").Return(fromAccount, nil)

	_, err := uc.Execute(transactionuc.CreateTransactionInput{
		FromAccountID: strPtr("from-id"),
		Amount:        200.0,
		Type:          entity.TransactionTypeWithdraw,
	})

	assert.ErrorIs(t, err, domainerrors.ErrInsufficientBalance)
}

func TestCreateTransaction_InvalidAmount(t *testing.T) {
	accountRepo := new(repomock.AccountRepositoryMock)
	txRepo := new(repomock.TransactionRepositoryMock)
	uc := transactionuc.NewCreateTransactionUseCase(accountRepo, txRepo)

	_, err := uc.Execute(transactionuc.CreateTransactionInput{
		FromAccountID: strPtr("from-id"),
		ToAccountID:   strPtr("to-id"),
		Amount:        0,
		Type:          entity.TransactionTypeTransfer,
	})

	assert.ErrorIs(t, err, domainerrors.ErrInvalidAmount)
}
