package account

import (
	"context"

	"github.com/user/internal-transfers/pkg/domain/transaction"
)

// Repository defines persistence operations for accounts and related transactions.
type Repository interface {
	Create(ctx context.Context, acc Account) error
	Find(ctx context.Context, id int64) (*Account, error)
	Begin(ctx context.Context) (Tx, error)
}

// Tx is a unit-of-work that groups account locks and transaction recording.
type Tx interface {
	FindForUpdate(ctx context.Context, ids ...int64) ([]Account, error)
	UpdateBalances(ctx context.Context, accounts ...Account) error
	RecordTransaction(ctx context.Context, tx transaction.Transaction) error
	Commit() error
	Rollback() error
}
