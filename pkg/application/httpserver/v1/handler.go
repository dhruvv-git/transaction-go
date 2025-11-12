package httpserver

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/user/internal-transfers/pkg/logic"
	"github.com/user/internal-transfers/pkg/service"
)

// Handler orchestrates HTTP concerns for the account use cases.
type Handler struct {
	createAccount     *logic.CreateAccountLogic
	getAccount        *logic.GetAccountLogic
	submitTransaction *logic.SubmitTransactionLogic
	logger            *log.Logger
}

// NewHandler wires HTTP dependencies for v1.
func NewHandler(usecase service.AccountUseCase, logger *log.Logger) *Handler {
	return &Handler{
		createAccount:     logic.NewCreateAccountLogic(usecase),
		getAccount:        logic.NewGetAccountLogic(usecase),
		submitTransaction: logic.NewSubmitTransactionLogic(usecase),
		logger:            logger,
	}
}

func (h *Handler) respondError(c *gin.Context, status int, message, logMsg string, args ...interface{}) {
	if logMsg != "" {
		h.logger.Printf(logMsg, args...)
	}
	c.JSON(status, gin.H{"error": message})
}

func (h *Handler) handleResult(c *gin.Context, result logic.ActionResult) {
	if result.Status >= http.StatusBadRequest {
		h.respondError(c, result.Status, result.Message, result.LogMsg, result.LogArgs...)
		return
	}

	if result.Body != nil {
		c.JSON(result.Status, result.Body)
		return
	}

	c.Status(result.Status)
}
