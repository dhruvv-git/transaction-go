package logic

import (
	"context"
	"errors"
	"net/http"

	"github.com/user/internal-transfers/pkg/application/httpserver/dto"
	"github.com/user/internal-transfers/pkg/domain/account"
	"github.com/user/internal-transfers/pkg/service"
)

// SubmitTransactionLogic handles move funds requests.
type SubmitTransactionLogic struct {
	usecase service.AccountUseCase
}

// NewSubmitTransactionLogic builds the logic helper.
func NewSubmitTransactionLogic(usecase service.AccountUseCase) *SubmitTransactionLogic {
	return &SubmitTransactionLogic{usecase: usecase}
}

func (l *SubmitTransactionLogic) Execute(ctx context.Context, request dto.TransactionDTO) ActionResult {
	if err := l.usecase.Transfer(ctx, request.SourceAccountID, request.DestinationAccountID, request.Amount); err != nil {
		var nf account.NotFoundError
		switch {
		case errors.As(err, &nf):
			msg := "account not found"
			switch nf.ID {
			case request.SourceAccountID:
				msg = "source account not found"
			case request.DestinationAccountID:
				msg = "destination account not found"
			}
			return ActionResult{
				Status:  http.StatusNotFound,
				Message: msg,
				LogMsg:  "transfer: %v",
				LogArgs: []interface{}{err},
			}
		case errors.Is(err, account.ErrInvalidAmount), errors.Is(err, account.ErrNegativeBalance), errors.Is(err, account.ErrInvalidID), errors.Is(err, service.ErrSourceDestinationDup):
			return ActionResult{
				Status:  http.StatusBadRequest,
				Message: err.Error(),
				LogMsg:  "transfer: %v",
				LogArgs: []interface{}{err},
			}
		case errors.Is(err, account.ErrInsufficientFunds):
			return ActionResult{
				Status:  http.StatusBadRequest,
				Message: "insufficient funds",
				LogMsg:  "transfer: %v",
				LogArgs: []interface{}{err},
			}
		default:
			return ActionResult{
				Status:  http.StatusInternalServerError,
				Message: "could not process transaction",
				LogMsg:  "transfer: %v",
				LogArgs: []interface{}{err},
			}
		}
	}

	return ActionResult{
		Status: http.StatusCreated,
	}
}
