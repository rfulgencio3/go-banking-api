package account

import (
	"time"

	domainerrors "github.com/go-banking-api/internal/domain/errors"
	"github.com/go-banking-api/internal/domain/entity"
	"github.com/go-banking-api/internal/domain/repository"
)

type UpdateAccountInput struct {
	ID       string
	Name     string
	Document string
}

type UpdateAccountOutput struct {
	Account *entity.Account
}

type UpdateAccountUseCase struct {
	accountRepo repository.AccountRepository
}

func NewUpdateAccountUseCase(repo repository.AccountRepository) *UpdateAccountUseCase {
	return &UpdateAccountUseCase{accountRepo: repo}
}

func (uc *UpdateAccountUseCase) Execute(input UpdateAccountInput) (*UpdateAccountOutput, error) {
	account, err := uc.accountRepo.FindByID(input.ID)
	if err != nil {
		return nil, err
	}

	if input.Document != account.Document {
		existing, err := uc.accountRepo.FindByDocument(input.Document)
		if err == nil && existing != nil && existing.ID != input.ID {
			return nil, domainerrors.ErrDuplicateDocument
		}
	}

	account.Name = input.Name
	account.Document = input.Document
	account.UpdatedAt = time.Now()

	if err := uc.accountRepo.Update(account); err != nil {
		return nil, err
	}

	return &UpdateAccountOutput{Account: account}, nil
}
