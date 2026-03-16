package transaction

import (
	"github.com/go-banking-api/internal/domain/entity"
	"github.com/go-banking-api/internal/domain/repository"
)

type GetTransactionUseCase struct {
	transactionRepo repository.TransactionRepository
}

func NewGetTransactionUseCase(repo repository.TransactionRepository) *GetTransactionUseCase {
	return &GetTransactionUseCase{transactionRepo: repo}
}

func (uc *GetTransactionUseCase) GetByID(id string) (*entity.Transaction, error) {
	return uc.transactionRepo.FindByID(id)
}

func (uc *GetTransactionUseCase) GetByAccountID(accountID string) ([]*entity.Transaction, error) {
	return uc.transactionRepo.FindByAccountID(accountID)
}
