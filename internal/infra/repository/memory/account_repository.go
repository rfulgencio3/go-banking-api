package memory

import (
	"sync"

	domainerrors "github.com/go-banking-api/internal/domain/errors"
	"github.com/go-banking-api/internal/domain/entity"
)

type AccountMemoryRepository struct {
	mu       sync.RWMutex
	accounts map[string]*entity.Account
}

func NewAccountMemoryRepository() *AccountMemoryRepository {
	return &AccountMemoryRepository{
		accounts: make(map[string]*entity.Account),
	}
}

func (r *AccountMemoryRepository) Create(account *entity.Account) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.accounts[account.ID] = account
	return nil
}

func (r *AccountMemoryRepository) FindByID(id string) (*entity.Account, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	account, ok := r.accounts[id]
	if !ok {
		return nil, domainerrors.ErrAccountNotFound
	}
	return account, nil
}

func (r *AccountMemoryRepository) FindAll() ([]*entity.Account, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	accounts := make([]*entity.Account, 0, len(r.accounts))
	for _, a := range r.accounts {
		accounts = append(accounts, a)
	}
	return accounts, nil
}

func (r *AccountMemoryRepository) FindByDocument(document string) (*entity.Account, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for _, a := range r.accounts {
		if a.Document == document {
			return a, nil
		}
	}
	return nil, domainerrors.ErrAccountNotFound
}

func (r *AccountMemoryRepository) Update(account *entity.Account) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.accounts[account.ID]; !ok {
		return domainerrors.ErrAccountNotFound
	}
	r.accounts[account.ID] = account
	return nil
}

func (r *AccountMemoryRepository) Delete(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.accounts[id]; !ok {
		return domainerrors.ErrAccountNotFound
	}
	delete(r.accounts, id)
	return nil
}
