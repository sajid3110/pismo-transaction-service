package http_test

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	mysqldriver "gorm.io/driver/mysql"
	"gorm.io/gorm"

	"visa/internal/accounts"
	"visa/internal/handlers"
	"visa/internal/routes"
	"visa/internal/transactions"

	"go.uber.org/zap"
)

func gormFromMock(t *testing.T, sqlDB *sql.DB) *gorm.DB {
	t.Helper()
	gdb, err := gorm.Open(mysqldriver.New(mysqldriver.Config{
		Conn:                      sqlDB,
		SkipInitializeWithVersion: true,
	}), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	return gdb
}

func testDeps(t *testing.T, sqlDB *sql.DB) *handlers.Deps {
	t.Helper()
	gdb := gormFromMock(t, sqlDB)
	accountRepo := accounts.NewRepository(gdb)
	txRepo := transactions.NewRepository(gdb)
	return handlers.NewDeps(
		zap.NewNop(),
		gdb,
		accounts.NewService(accountRepo),
		transactions.NewService(accountRepo, txRepo),
	)
}

func TestHealthOK(t *testing.T) {
	mockDB, mock, err := sqlmock.New(sqlmock.MonitorPingsOption(true))
	if err != nil {
		t.Fatal(err)
	}
	defer mockDB.Close()
	mock.ExpectPing()
	mock.ExpectPing()

	handler := routes.NewRouter(testDeps(t, mockDB))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/health", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
}

func TestHealthDBDown(t *testing.T) {
	mockDB, mock, err := sqlmock.New(sqlmock.MonitorPingsOption(true))
	if err != nil {
		t.Fatal(err)
	}
	defer mockDB.Close()
	mock.ExpectPing()
	mock.ExpectPing().WillReturnError(sql.ErrConnDone)

	handler := routes.NewRouter(testDeps(t, mockDB))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/health", nil))

	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status=%d", rec.Code)
	}
}

func TestCreateAccountValidation(t *testing.T) {
	mockDB, _, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer mockDB.Close()

	handler := routes.NewRouter(testDeps(t, mockDB))
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/v1/accounts", bytes.NewBufferString(`{"document_number":""}`))
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status=%d", rec.Code)
	}
}

func TestCreateTransactionValidation(t *testing.T) {
	mockDB, _, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer mockDB.Close()

	handler := routes.NewRouter(testDeps(t, mockDB))
	body := bytes.NewBufferString(`{"account_id":"","operation_type_id":1,"amount":10,"event_date":"2026-05-17T00:00:00Z"}`)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/v1/transactions", body))

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
}

func TestCreateTransactionAccountNotFound(t *testing.T) {
	mockDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer mockDB.Close()

	mock.ExpectQuery("SELECT count\\(\\*\\) FROM `accounts`").
		WithArgs("550e8400-e29b-41d4-a716-446655440099").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))

	handler := routes.NewRouter(testDeps(t, mockDB))
	payload := map[string]any{
		"account_id":        "550e8400-e29b-41d4-a716-446655440099",
		"operation_type_id": 1,
		"amount":            10,
		"event_date":        time.Now().UTC().Format(time.RFC3339),
	}
	b, _ := json.Marshal(payload)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/v1/transactions", bytes.NewReader(b)))

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
}
