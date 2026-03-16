package account

import (
	domainerrors "github.com/go-banking-api/internal/domain/errors"
	"github.com/go-banking-api/internal/domain/repository"
)

type DeleteAccountUseCase struct {
	accountRepo     repository.AccountRepository
	transactionRepo repository.TransactionRepository
}

func NewDeleteAccountUseCase(accountRepo repository.AccountRepository, transactionRepo repository.TransactionRepository) *DeleteAccountUseCase {
	return &DeleteAccountUseCase{
		accountRepo:     accountRepo,
		transactionRepo: transactionRepo,
	}
}

func (uc *DeleteAccountUseCase) Execute(id string) error {
	if _, err := uc.accountRepo.FindByID(id); err != nil {
		return err
	}

	has, err := uc.transactionRepo.HasTransactions(id)
	if err != nil {
		return err
	}
	if has {
		return domainerrors.ErrAccountHasTransactions
	}

	return uc.accountRepo.Delete(id)
}
