package postgres

import (
	"context"
	"database/sql"
	"errors"
	"sort"

	"github.com/lib/pq"
	"github.com/shopspring/decimal"

	"github.com/user/internal-transfers/pkg/domain/account"
	"github.com/user/internal-transfers/pkg/domain/transaction"
)

// NewAccountRepository binds Postgres persistence to the repository interface.
func NewAccountRepository(db *sql.DB) account.Repository {
	return &accountRepository{db: db}
}

type accountRepository struct {
	db *sql.DB
}

func (r *accountRepository) Create(ctx context.Context, acc account.Account) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO accounts (account_id, balance)
		VALUES ($1, $2)
	`, acc.ID, acc.Balance.String())
	if err != nil && isUniqueViolation(err) {
		return account.ErrAlreadyExists
	}
	return err
}

func (r *accountRepository) Find(ctx context.Context, id int64) (*account.Account, error) {
	var balanceStr string
	if err := r.db.QueryRowContext(ctx, `
		SELECT balance
		FROM accounts
		WHERE account_id = $1
	`, id).Scan(&balanceStr); err != nil {
		if err == sql.ErrNoRows {
			return nil, account.NotFoundError{ID: id}
		}
		return nil, err
	}
	balance, err := decimal.NewFromString(balanceStr)
	if err != nil {
		return nil, err
	}
	return &account.Account{ID: id, Balance: balance}, nil
}

func (r *accountRepository) Begin(ctx context.Context) (account.Tx, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	return &accountTx{tx: tx}, nil
}

type accountTx struct {
	tx *sql.Tx
}

func (t *accountTx) FindForUpdate(ctx context.Context, ids ...int64) ([]account.Account, error) {
	unique := map[int64]struct{}{}
	for _, id := range ids {
		unique[id] = struct{}{}
	}

	order := make([]int64, 0, len(unique))
	for id := range unique {
		order = append(order, id)
	}
	sort.Slice(order, func(i, j int) bool { return order[i] < order[j] })

	accounts := make([]account.Account, 0, len(order))
	for _, id := range order {
		var balStr string
		if err := t.tx.QueryRowContext(ctx, `
			SELECT balance FROM accounts WHERE account_id = $1 FOR UPDATE
		`, id).Scan(&balStr); err != nil {
			if err == sql.ErrNoRows {
				return nil, account.NotFoundError{ID: id}
			}
			return nil, err
		}
		bal, err := decimal.NewFromString(balStr)
		if err != nil {
			return nil, err
		}
		accounts = append(accounts, account.Account{
			ID:      id,
			Balance: bal,
		})
	}
	return accounts, nil
}

func (t *accountTx) UpdateBalances(ctx context.Context, accounts ...account.Account) error {
	for _, acc := range accounts {
		if _, err := t.tx.ExecContext(ctx, `
			UPDATE accounts SET balance = $1 WHERE account_id = $2
		`, acc.Balance.String(), acc.ID); err != nil {
			return err
		}
	}
	return nil
}

func (t *accountTx) RecordTransaction(ctx context.Context, txRecord transaction.Transaction) error {
	_, err := t.tx.ExecContext(ctx, `
		INSERT INTO transactions (source_account_id, destination_account_id, amount)
		VALUES ($1, $2, $3)
	`, txRecord.SourceAccountID, txRecord.DestinationAccountID, txRecord.Amount.String())
	return err
}

func (t *accountTx) Commit() error {
	return t.tx.Commit()
}

func (t *accountTx) Rollback() error {
	return t.tx.Rollback()
}

func isUniqueViolation(err error) bool {
	var pqErr *pq.Error
	return errors.As(err, &pqErr) && pqErr.Code == "23505"
}
