package errors

import "errors"

var (
	ErrAccountNotFound       = errors.New("account not found")
	ErrTransactionNotFound   = errors.New("transaction not found")
	ErrInsufficientBalance   = errors.New("insufficient balance")
	ErrAccountHasTransactions = errors.New("account has transactions and cannot be deleted")
	ErrDuplicateDocument     = errors.New("document already registered")
	ErrInvalidAmount         = errors.New("amount must be greater than zero")
	ErrFromAccountRequired   = errors.New("from_account_id is required for this transaction type")
	ErrToAccountRequired     = errors.New("to_account_id is required for this transaction type")
	ErrSameAccount           = errors.New("from and to accounts must be different")
)
