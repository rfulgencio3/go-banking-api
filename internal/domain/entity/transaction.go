package entity

import "time"

type TransactionType string

const (
	TransactionTypeTransfer TransactionType = "TRANSFER"
	TransactionTypeDeposit  TransactionType = "DEPOSIT"
	TransactionTypeWithdraw TransactionType = "WITHDRAW"
)

type Transaction struct {
	ID            string          `json:"id"`
	FromAccountID *string         `json:"from_account_id"`
	ToAccountID   *string         `json:"to_account_id"`
	Amount        float64         `json:"amount"`
	Type          TransactionType `json:"type"`
	CreatedAt     time.Time       `json:"created_at"`
}

func NewTransaction(id string, fromAccountID, toAccountID *string, amount float64, txType TransactionType) *Transaction {
	return &Transaction{
		ID:            id,
		FromAccountID: fromAccountID,
		ToAccountID:   toAccountID,
		Amount:        amount,
		Type:          txType,
		CreatedAt:     time.Now(),
	}
}
