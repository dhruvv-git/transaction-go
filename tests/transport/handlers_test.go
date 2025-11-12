package transport_test

import (
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/golang/mock/gomock"
	"github.com/shopspring/decimal"

	"github.com/user/internal-transfers/mocks"
	"github.com/user/internal-transfers/pkg/application/httpserver"
	"github.com/user/internal-transfers/pkg/domain/account"
)

func init() {
	gin.SetMode(gin.TestMode)
}

func setupTestServer(t *testing.T) (*gin.Engine, *mocks.MockAccountUseCase, func()) {
	t.Helper()

	ctrl := gomock.NewController(t)
	mockSvc := mocks.NewMockAccountUseCase(ctrl)

	logger := log.New(io.Discard, "", 0)
	router := httpserver.NewRouter(mockSvc, logger)

	return router, mockSvc, func() { ctrl.Finish() }
}

func TestCreateAccountReturnsCreated(t *testing.T) {
	router, mockSvc, cleanup := setupTestServer(t)
	defer cleanup()

	mockSvc.EXPECT().
		CreateAccount(gomock.Any(), int64(123), decimal.RequireFromString("100.23344")).
		Return(nil)

	req := httptest.NewRequest(http.MethodPost, "/accounts", strings.NewReader(`{"account_id":123,"initial_balance":"100.23344"}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201 created, got %d", rec.Code)
	}
}

func TestGetAccountNotFound(t *testing.T) {
	router, mockSvc, cleanup := setupTestServer(t)
	defer cleanup()

	mockSvc.EXPECT().
		GetAccount(gomock.Any(), int64(999)).
		Return(nil, account.ErrNotFound)

	req := httptest.NewRequest(http.MethodGet, "/accounts/999", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404 when account missing, got %d", rec.Code)
	}
}

func TestTransferInsufficientFunds(t *testing.T) {
	router, mockSvc, cleanup := setupTestServer(t)
	defer cleanup()

	mockSvc.EXPECT().
		Transfer(gomock.Any(), int64(1), int64(2), decimal.RequireFromString("60")).
		Return(account.ErrInsufficientFunds)

	req := httptest.NewRequest(http.MethodPost, "/transactions", strings.NewReader(`{"source_account_id":1,"destination_account_id":2,"amount":"60"}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 insufficient funds, got %d", rec.Code)
	}
}

func TestTransferHighThroughput(t *testing.T) {
	router, mockSvc, cleanup := setupTestServer(t)
	defer cleanup()

	const concurrency = 8
	mockSvc.EXPECT().
		Transfer(gomock.Any(), int64(1), int64(2), decimal.RequireFromString("1")).
		Return(nil).
		Times(concurrency)

	var wg sync.WaitGroup
	wg.Add(concurrency)

	for i := 0; i < concurrency; i++ {
		go func() {
			defer wg.Done()
			req := httptest.NewRequest(http.MethodPost, "/transactions", strings.NewReader(`{"source_account_id":1,"destination_account_id":2,"amount":"1"}`))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)
			if rec.Code != http.StatusCreated {
				t.Errorf("expected 201, got %d", rec.Code)
			}
		}()
	}

	wg.Wait()
}

func TestCreateAccountValidationFail(t *testing.T) {
	router, mockSvc, cleanup := setupTestServer(t)
	defer cleanup()

	req := httptest.NewRequest(http.MethodPost, "/accounts", strings.NewReader(`{"account_id":0,"initial_balance":"-10"}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 from validation, got %d", rec.Code)
	}
	mockSvc.EXPECT().CreateAccount(gomock.Any(), gomock.Any(), gomock.Any()).Times(0)
}

func TestTransactionValidationFail(t *testing.T) {
	router, mockSvc, cleanup := setupTestServer(t)
	defer cleanup()

	req := httptest.NewRequest(http.MethodPost, "/transactions", strings.NewReader(`{"source_account_id":1,"destination_account_id":2,"amount":"0"}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 from validation, got %d", rec.Code)
	}
	mockSvc.EXPECT().Transfer(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).Times(0)
}
