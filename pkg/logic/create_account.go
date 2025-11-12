package logic

import (
	"context"
	"errors"
	"net/http"

	"github.com/user/internal-transfers/pkg/application/httpserver/dto"
	"github.com/user/internal-transfers/pkg/domain/account"
	"github.com/user/internal-transfers/pkg/service"
)

// CreateAccountLogic handles the business decisions for account creation.
type CreateAccountLogic struct {
	usecase service.AccountUseCase
}

// NewCreateAccountLogic creates a new logic instance.
func NewCreateAccountLogic(usecase service.AccountUseCase) *CreateAccountLogic {
	return &CreateAccountLogic{usecase: usecase}
}

func (l *CreateAccountLogic) Execute(ctx context.Context, request dto.CreateAccountDTO) ActionResult {
	if err := l.usecase.CreateAccount(ctx, request.AccountID, request.InitialBalance); err != nil {
		switch {
		case errors.Is(err, account.ErrAlreadyExists):
			return ActionResult{
				Status:  http.StatusConflict,
				Message: "account already exists",
				LogMsg:  "create account: %v",
				LogArgs: []interface{}{err},
			}
		case errors.Is(err, account.ErrInvalidID), errors.Is(err, account.ErrInvalidAmount), errors.Is(err, account.ErrNegativeBalance):
			return ActionResult{
				Status:  http.StatusBadRequest,
				Message: err.Error(),
				LogMsg:  "create account: %v",
				LogArgs: []interface{}{err},
			}
		default:
			return ActionResult{
				Status:  http.StatusInternalServerError,
				Message: "could not create account",
				LogMsg:  "create account: %v",
				LogArgs: []interface{}{err},
			}
		}
	}

	return ActionResult{
		Status: http.StatusCreated,
	}
}
