package memory

import (
	"sync"

	domainerrors "github.com/go-banking-api/internal/domain/errors"
	"github.com/go-banking-api/internal/domain/entity"
)

type TransactionMemoryRepository struct {
	mu           sync.RWMutex
	transactions map[string]*entity.Transaction
	byAccount    map[string][]string // accountID -> []transactionID
}

func NewTransactionMemoryRepository() *TransactionMemoryRepository {
	return &TransactionMemoryRepository{
		transactions: make(map[string]*entity.Transaction),
		byAccount:    make(map[string][]string),
	}
}

func (r *TransactionMemoryRepository) Create(tx *entity.Transaction) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.transactions[tx.ID] = tx

	if tx.FromAccountID != nil {
		r.byAccount[*tx.FromAccountID] = append(r.byAccount[*tx.FromAccountID], tx.ID)
	}
	if tx.ToAccountID != nil {
		r.byAccount[*tx.ToAccountID] = append(r.byAccount[*tx.ToAccountID], tx.ID)
	}

	return nil
}

func (r *TransactionMemoryRepository) FindByID(id string) (*entity.Transaction, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	tx, ok := r.transactions[id]
	if !ok {
		return nil, domainerrors.ErrTransactionNotFound
	}
	return tx, nil
}

func (r *TransactionMemoryRepository) FindByAccountID(accountID string) ([]*entity.Transaction, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	ids, ok := r.byAccount[accountID]
	if !ok {
		return []*entity.Transaction{}, nil
	}

	result := make([]*entity.Transaction, 0, len(ids))
	for _, id := range ids {
		if tx, exists := r.transactions[id]; exists {
			result = append(result, tx)
		}
	}
	return result, nil
}

func (r *TransactionMemoryRepository) HasTransactions(accountID string) (bool, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	ids, ok := r.byAccount[accountID]
	return ok && len(ids) > 0, nil
}
