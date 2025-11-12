package transaction

import (
	"time"

	"github.com/shopspring/decimal"
)

// Transaction captures a single transfer between accounts.
type Transaction struct {
	SourceAccountID      int64
	DestinationAccountID int64
	Amount               decimal.Decimal
	CreatedAt            time.Time
}
