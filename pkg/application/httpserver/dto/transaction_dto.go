package dto

import (
	"errors"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/shopspring/decimal"
)

type TransactionDTO struct {
	SourceAccountID      int64           `json:"source_account_id"`
	DestinationAccountID int64           `json:"destination_account_id"`
	Amount               decimal.Decimal `json:"amount"`
}

func (d TransactionDTO) Validate() error {
	return validation.ValidateStruct(&d,
		validation.Field(&d.SourceAccountID, validation.Required, validation.Min(int64(1))),
		validation.Field(&d.DestinationAccountID, validation.Required, validation.Min(int64(1))),
		validation.Field(&d.Amount,
			validation.Required,
			validation.By(func(value interface{}) error {
				dec, ok := value.(decimal.Decimal)
				if !ok {
					return errors.New("invalid amount")
				}
				if dec.Cmp(decimal.Zero) <= 0 {
					return errors.New("amount must be greater than zero")
				}
				return nil
			}),
		),
	)
}
