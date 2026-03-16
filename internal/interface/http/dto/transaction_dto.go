package dto

import (
	"time"

	"github.com/go-banking-api/internal/domain/entity"
)

type CreateTransactionRequest struct {
	FromAccountID *string                `json:"from_account_id" example:"550e8400-e29b-41d4-a716-446655440000"`
	ToAccountID   *string                `json:"to_account_id" example:"550e8400-e29b-41d4-a716-446655440001"`
	Amount        float64                `json:"amount" binding:"required,gt=0" example:"250.00"`
	Type          entity.TransactionType `json:"type" binding:"required" example:"TRANSFER"`
}

type TransactionResponse struct {
	ID            string                 `json:"id" example:"550e8400-e29b-41d4-a716-446655440002"`
	FromAccountID *string                `json:"from_account_id,omitempty" example:"550e8400-e29b-41d4-a716-446655440000"`
	ToAccountID   *string                `json:"to_account_id,omitempty" example:"550e8400-e29b-41d4-a716-446655440001"`
	Amount        float64                `json:"amount" example:"250.00"`
	Type          entity.TransactionType `json:"type" example:"TRANSFER"`
	CreatedAt     time.Time              `json:"created_at"`
}
