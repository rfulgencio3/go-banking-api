package entity

import (
	"time"
)

type Account struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Document  string    `json:"document"`
	Balance   float64   `json:"balance"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func NewAccount(id, name, document string) *Account {
	now := time.Now()
	return &Account{
		ID:        id,
		Name:      name,
		Document:  document,
		Balance:   0,
		CreatedAt: now,
		UpdatedAt: now,
	}
}

func (a *Account) Credit(amount float64) {
	a.Balance += amount
	a.UpdatedAt = time.Now()
}

func (a *Account) Debit(amount float64) {
	a.Balance -= amount
	a.UpdatedAt = time.Now()
}

func (a *Account) HasSufficientBalance(amount float64) bool {
	return a.Balance >= amount
}
