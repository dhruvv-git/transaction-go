package logic

import (
	"context"
	"errors"
	"net/http"

	"github.com/shopspring/decimal"

	"github.com/user/internal-transfers/pkg/domain/account"
	"github.com/user/internal-transfers/pkg/service"
)

// AccountResponse is returned to HTTP callers.
type AccountResponse struct {
	AccountID int64           `json:"account_id"`
	Balance   decimal.Decimal `json:"balance"`
}

// GetAccountLogic handles fetching account state.
type GetAccountLogic struct {
	usecase service.AccountUseCase
}

// NewGetAccountLogic constructs the logic helper.
func NewGetAccountLogic(usecase service.AccountUseCase) *GetAccountLogic {
	return &GetAccountLogic{usecase: usecase}
}

func (l *GetAccountLogic) Execute(ctx context.Context, accountID int64) ActionResult {
	acc, err := l.usecase.GetAccount(ctx, accountID)
	if err != nil {
		if errors.Is(err, account.ErrNotFound) {
			return ActionResult{
				Status:  http.StatusNotFound,
				Message: err.Error(),
				LogMsg:  "get account: %v",
				LogArgs: []interface{}{err},
			}
		}
		return ActionResult{
			Status:  http.StatusInternalServerError,
			Message: "could not fetch account",
			LogMsg:  "get account: %v",
			LogArgs: []interface{}{err},
		}
	}

	return ActionResult{
		Status: http.StatusOK,
		Body: AccountResponse{
			AccountID: acc.ID,
			Balance:   acc.Balance,
		},
	}
}
