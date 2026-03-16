package repository

import "github.com/go-banking-api/internal/domain/entity"

type AccountRepository interface {
	Create(account *entity.Account) error
	FindByID(id string) (*entity.Account, error)
	FindAll() ([]*entity.Account, error)
	FindByDocument(document string) (*entity.Account, error)
	Update(account *entity.Account) error
	Delete(id string) error
}
