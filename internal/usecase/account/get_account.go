package account

import (
	"github.com/go-banking-api/internal/domain/entity"
	"github.com/go-banking-api/internal/domain/repository"
)

type GetAccountUseCase struct {
	accountRepo repository.AccountRepository
}

func NewGetAccountUseCase(repo repository.AccountRepository) *GetAccountUseCase {
	return &GetAccountUseCase{accountRepo: repo}
}

func (uc *GetAccountUseCase) GetByID(id string) (*entity.Account, error) {
	return uc.accountRepo.FindByID(id)
}

func (uc *GetAccountUseCase) GetAll() ([]*entity.Account, error) {
	return uc.accountRepo.FindAll()
}
