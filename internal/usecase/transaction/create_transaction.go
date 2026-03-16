package transaction

import (
	"github.com/google/uuid"
	domainerrors "github.com/go-banking-api/internal/domain/errors"
	"github.com/go-banking-api/internal/domain/entity"
	"github.com/go-banking-api/internal/domain/repository"
)

type CreateTransactionInput struct {
	FromAccountID *string
	ToAccountID   *string
	Amount        float64
	Type          entity.TransactionType
}

type CreateTransactionOutput struct {
	Transaction *entity.Transaction
}

type CreateTransactionUseCase struct {
	accountRepo     repository.AccountRepository
	transactionRepo repository.TransactionRepository
}

func NewCreateTransactionUseCase(accountRepo repository.AccountRepository, transactionRepo repository.TransactionRepository) *CreateTransactionUseCase {
	return &CreateTransactionUseCase{
		accountRepo:     accountRepo,
		transactionRepo: transactionRepo,
	}
}

func (uc *CreateTransactionUseCase) Execute(input CreateTransactionInput) (*CreateTransactionOutput, error) {
	if input.Amount <= 0 {
		return nil, domainerrors.ErrInvalidAmount
	}

	switch input.Type {
	case entity.TransactionTypeTransfer:
		return uc.executeTransfer(input)
	case entity.TransactionTypeDeposit:
		return uc.executeDeposit(input)
	case entity.TransactionTypeWithdraw:
		return uc.executeWithdraw(input)
	default:
		return nil, domainerrors.ErrInvalidAmount
	}
}

func (uc *CreateTransactionUseCase) executeTransfer(input CreateTransactionInput) (*CreateTransactionOutput, error) {
	if input.FromAccountID == nil {
		return nil, domainerrors.ErrFromAccountRequired
	}
	if input.ToAccountID == nil {
		return nil, domainerrors.ErrToAccountRequired
	}
	if *input.FromAccountID == *input.ToAccountID {
		return nil, domainerrors.ErrSameAccount
	}

	fromAccount, err := uc.accountRepo.FindByID(*input.FromAccountID)
	if err != nil {
		return nil, err
	}

	toAccount, err := uc.accountRepo.FindByID(*input.ToAccountID)
	if err != nil {
		return nil, err
	}

	if !fromAccount.HasSufficientBalance(input.Amount) {
		return nil, domainerrors.ErrInsufficientBalance
	}

	fromAccount.Debit(input.Amount)
	toAccount.Credit(input.Amount)

	if err := uc.accountRepo.Update(fromAccount); err != nil {
		return nil, err
	}
	if err := uc.accountRepo.Update(toAccount); err != nil {
		fromAccount.Credit(input.Amount)
		_ = uc.accountRepo.Update(fromAccount)
		return nil, err
	}

	tx := entity.NewTransaction(uuid.NewString(), input.FromAccountID, input.ToAccountID, input.Amount, entity.TransactionTypeTransfer)
	if err := uc.transactionRepo.Create(tx); err != nil {
		return nil, err
	}

	return &CreateTransactionOutput{Transaction: tx}, nil
}

func (uc *CreateTransactionUseCase) executeDeposit(input CreateTransactionInput) (*CreateTransactionOutput, error) {
	if input.ToAccountID == nil {
		return nil, domainerrors.ErrToAccountRequired
	}

	toAccount, err := uc.accountRepo.FindByID(*input.ToAccountID)
	if err != nil {
		return nil, err
	}

	toAccount.Credit(input.Amount)
	if err := uc.accountRepo.Update(toAccount); err != nil {
		return nil, err
	}

	tx := entity.NewTransaction(uuid.NewString(), nil, input.ToAccountID, input.Amount, entity.TransactionTypeDeposit)
	if err := uc.transactionRepo.Create(tx); err != nil {
		return nil, err
	}

	return &CreateTransactionOutput{Transaction: tx}, nil
}

func (uc *CreateTransactionUseCase) executeWithdraw(input CreateTransactionInput) (*CreateTransactionOutput, error) {
	if input.FromAccountID == nil {
		return nil, domainerrors.ErrFromAccountRequired
	}

	fromAccount, err := uc.accountRepo.FindByID(*input.FromAccountID)
	if err != nil {
		return nil, err
	}

	if !fromAccount.HasSufficientBalance(input.Amount) {
		return nil, domainerrors.ErrInsufficientBalance
	}

	fromAccount.Debit(input.Amount)
	if err := uc.accountRepo.Update(fromAccount); err != nil {
		return nil, err
	}

	tx := entity.NewTransaction(uuid.NewString(), input.FromAccountID, nil, input.Amount, entity.TransactionTypeWithdraw)
	if err := uc.transactionRepo.Create(tx); err != nil {
		return nil, err
	}

	return &CreateTransactionOutput{Transaction: tx}, nil
}
