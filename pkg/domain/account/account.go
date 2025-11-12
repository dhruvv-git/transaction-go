package account

import (
	"errors"

	"github.com/shopspring/decimal"
)

var (
	ErrNegativeBalance   = errors.New("account balance cannot be negative")
	ErrInsufficientFunds = errors.New("insufficient funds")
	ErrInvalidAmount     = errors.New("amount must be positive")
	ErrInvalidID         = errors.New("account id must be positive")
)

// Account represents the balance state of a single account.
type Account struct {
	ID      int64
	Balance decimal.Decimal
}

// NewAccount constructs an Account with the provided starting balance.
func NewAccount(id int64, balance decimal.Decimal) (*Account, error) {
	if id <= 0 {
		return nil, ErrInvalidID
	}
	if balance.IsNegative() {
		return nil, ErrNegativeBalance
	}
	return &Account{ID: id, Balance: balance}, nil
}

func (a *Account) Credit(amount decimal.Decimal) error {
	if amount.Cmp(decimal.Zero) <= 0 {
		return ErrInvalidAmount
	}
	a.Balance = a.Balance.Add(amount)
	return nil
}

func (a *Account) Debit(amount decimal.Decimal) error {
	if amount.Cmp(decimal.Zero) <= 0 {
		return ErrInvalidAmount
	}
	if a.Balance.Cmp(amount) < 0 {
		return ErrInsufficientFunds
	}
	a.Balance = a.Balance.Sub(amount)
	return nil
}
