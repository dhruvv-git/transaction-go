package httpserver

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/user/internal-transfers/pkg/application/httpserver/dto"
)

func (h *Handler) SubmitTransaction(c *gin.Context) {
	var request dto.TransactionDTO
	if err := c.ShouldBindJSON(&request); err != nil {
		h.respondError(c, http.StatusBadRequest, "invalid payload", "submit transaction payload: %v", err)
		return
	}

	if err := request.Validate(); err != nil {
		h.respondError(c, http.StatusBadRequest, err.Error(), "submit transaction validation: %v", err)
		return
	}

	result := h.submitTransaction.Execute(c.Request.Context(), request)
	h.handleResult(c, result)
}
