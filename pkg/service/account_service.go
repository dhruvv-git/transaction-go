package service

import (
	"context"
	"errors"
	"log"
	"time"

	"github.com/shopspring/decimal"

	"github.com/user/internal-transfers/pkg/domain/account"
	"github.com/user/internal-transfers/pkg/domain/transaction"
)

//go:generate mockgen -destination=../../mocks/mock_account_usecase.go -package=mocks github.com/user/internal-transfers/pkg/service AccountUseCase

// AccountUseCase defines the business operations exposed by the account module.
type AccountUseCase interface {
	CreateAccount(ctx context.Context, id int64, balance decimal.Decimal) error
	GetAccount(ctx context.Context, id int64) (*account.Account, error)
	Transfer(ctx context.Context, sourceID, destinationID int64, amount decimal.Decimal) error
}

// AccountService orchestrates account operations with domain compliance.
type AccountService struct {
	repo   account.Repository
	logger *log.Logger
}

// NewAccountService wires repository dependencies.
func NewAccountService(repo account.Repository, logger *log.Logger) AccountUseCase {
	return &AccountService{
		repo:   repo,
		logger: logger,
	}
}

// CreateAccount registers a new account in the system.
func (s *AccountService) CreateAccount(ctx context.Context, id int64, balance decimal.Decimal) error {
	acc, err := account.NewAccount(id, balance)
	if err != nil {
		return err
	}
	if err := s.repo.Create(ctx, *acc); err != nil {
		return err
	}
	s.logger.Printf("created account %d", acc.ID)
	return nil
}

// GetAccount returns the current account state.
func (s *AccountService) GetAccount(ctx context.Context, id int64) (*account.Account, error) {
	acc, err := s.repo.Find(ctx, id)
	if err != nil {
		return nil, err
	}
	return acc, nil
}

// Transfer moves funds between source and destination accounts.
func (s *AccountService) Transfer(ctx context.Context, sourceID, destinationID int64, amount decimal.Decimal) error {
	if sourceID == destinationID {
		return ErrSourceDestinationDup
	}
	if amount.Cmp(decimal.Zero) <= 0 {
		return account.ErrInvalidAmount
	}

	tx, err := s.repo.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	accounts, err := tx.FindForUpdate(ctx, sourceID, destinationID)
	if err != nil {
		return err
	}

	var srcAcc, dstAcc *account.Account
	for i := range accounts {
		switch accounts[i].ID {
		case sourceID:
			srcAcc = &accounts[i]
		case destinationID:
			dstAcc = &accounts[i]
		}
	}

	if srcAcc == nil {
		return account.NotFoundError{ID: sourceID}
	}
	if dstAcc == nil {
		return account.NotFoundError{ID: destinationID}
	}

	if err := srcAcc.Debit(amount); err != nil {
		return err
	}
	if err := dstAcc.Credit(amount); err != nil {
		return err
	}

	if err := tx.UpdateBalances(ctx, *srcAcc, *dstAcc); err != nil {
		return err
	}

	if err := tx.RecordTransaction(ctx, transaction.Transaction{
		SourceAccountID:      sourceID,
		DestinationAccountID: destinationID,
		Amount:               amount,
		CreatedAt:            time.Now(),
	}); err != nil {
		return err
	}

	if err := tx.Commit(); err != nil {
		return err
	}

	s.logger.Printf("transferred %s from %d to %d", amount, sourceID, destinationID)
	return nil
}

var ErrSourceDestinationDup = errors.New("source and destination must differ")
