package dto

import (
	"errors"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/shopspring/decimal"
)

type CreateAccountDTO struct {
	AccountID      int64           `json:"account_id"`
	InitialBalance decimal.Decimal `json:"initial_balance"`
}

func (d CreateAccountDTO) Validate() error {
	return validation.ValidateStruct(&d,
		validation.Field(&d.AccountID, validation.Required, validation.Min(int64(1))),
		validation.Field(&d.InitialBalance,
			validation.Required,
			validation.By(func(value interface{}) error {
				dec, ok := value.(decimal.Decimal)
				if !ok {
					return errors.New("invalid balance")
				}
				if dec.IsNegative() {
					return errors.New("initial balance cannot be negative")
				}
				return nil
			}),
		),
	)
}
