package httpserver

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/user/internal-transfers/pkg/application/httpserver/dto"
)

func (h *Handler) CreateAccount(c *gin.Context) {
	var request dto.CreateAccountDTO
	if err := c.ShouldBindJSON(&request); err != nil {
		h.respondError(c, http.StatusBadRequest, "invalid payload", "create account payload: %v", err)
		return
	}

	if err := request.Validate(); err != nil {
		h.respondError(c, http.StatusBadRequest, err.Error(), "create account validation: %v", err)
		return
	}

	result := h.createAccount.Execute(c.Request.Context(), request)
	h.handleResult(c, result)
}
