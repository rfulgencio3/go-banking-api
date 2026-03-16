package account

import (
	"time"

	"github.com/google/uuid"
	domainerrors "github.com/go-banking-api/internal/domain/errors"
	"github.com/go-banking-api/internal/domain/entity"
	"github.com/go-banking-api/internal/domain/repository"
)

type CreateAccountInput struct {
	Name     string
	Document string
}

type CreateAccountOutput struct {
	Account *entity.Account
}

type CreateAccountUseCase struct {
	accountRepo repository.AccountRepository
}

func NewCreateAccountUseCase(repo repository.AccountRepository) *CreateAccountUseCase {
	return &CreateAccountUseCase{accountRepo: repo}
}

func (uc *CreateAccountUseCase) Execute(input CreateAccountInput) (*CreateAccountOutput, error) {
	existing, err := uc.accountRepo.FindByDocument(input.Document)
	if err == nil && existing != nil {
		return nil, domainerrors.ErrDuplicateDocument
	}

	account := entity.NewAccount(uuid.NewString(), input.Name, input.Document)
	account.CreatedAt = time.Now()
	account.UpdatedAt = account.CreatedAt

	if err := uc.accountRepo.Create(account); err != nil {
		return nil, err
	}

	return &CreateAccountOutput{Account: account}, nil
}
