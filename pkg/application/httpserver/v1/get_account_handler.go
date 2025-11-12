package httpserver

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func (h *Handler) GetAccount(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("account_id"), 10, 64)
	if err != nil || id <= 0 {
		h.respondError(c, http.StatusBadRequest, "invalid account id", "get account: %v", err)
		return
	}

	result := h.getAccount.Execute(c.Request.Context(), id)
	h.handleResult(c, result)
}
