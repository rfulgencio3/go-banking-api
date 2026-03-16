package repository

import "github.com/go-banking-api/internal/domain/entity"

type TransactionRepository interface {
	Create(transaction *entity.Transaction) error
	FindByID(id string) (*entity.Transaction, error)
	FindByAccountID(accountID string) ([]*entity.Transaction, error)
	HasTransactions(accountID string) (bool, error)
}
