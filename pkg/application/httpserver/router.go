package httpserver

import (
	"log"

	"github.com/gin-gonic/gin"

	v1 "github.com/user/internal-transfers/pkg/application/httpserver/v1"
	"github.com/user/internal-transfers/pkg/service"
)

// NewRouter wires the HTTP handlers for v1 endpoints.
func NewRouter(usecase service.AccountUseCase, logger *log.Logger) *gin.Engine {
	handler := v1.NewHandler(usecase, logger)

	router := gin.New()
	router.Use(gin.Recovery())
	router.POST("/accounts", handler.CreateAccount)
	router.GET("/accounts/:account_id", handler.GetAccount)
	router.POST("/transactions", handler.SubmitTransaction)
	return router
}
