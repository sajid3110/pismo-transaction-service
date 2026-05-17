package transactions

import (
	"context"
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	mysqldriver "gorm.io/driver/mysql"
	"gorm.io/gorm"

	transactiondomain "visa/internal/domain/transaction"
	apperrors "visa/internal/errors"
	"github.com/shopspring/decimal"
)

func newRepo(t *testing.T) (Repository, sqlmock.Sqlmock) {
	t.Helper()
	sqlDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })

	gdb, err := gorm.Open(mysqldriver.New(mysqldriver.Config{
		Conn:                      sqlDB,
		SkipInitializeWithVersion: true,
	}), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	return NewRepository(gdb), mock
}

func TestGORMRepository_OperationTypeExists(t *testing.T) {
	repo, mock := newRepo(t)

	mock.ExpectQuery("SELECT count\\(\\*\\) FROM `operation_types`").
		WithArgs(1).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))

	ok, err := repo.OperationTypeExists(context.Background(), 1)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("expected true")
	}
}

func TestGORMRepository_GetByID_NotFound(t *testing.T) {
	repo, mock := newRepo(t)

	mock.ExpectQuery("SELECT .* FROM `transactions`").
		WithArgs("missing", 1).
		WillReturnError(gorm.ErrRecordNotFound)

	_, err := repo.GetByID(context.Background(), "missing")
	if !errors.Is(err, apperrors.ErrNotFound) {
		t.Fatalf("got %v", err)
	}
}

func TestGORMRepository_Create(t *testing.T) {
	repo, mock := newRepo(t)

	mock.ExpectBegin()
	mock.ExpectExec("INSERT INTO `transactions`").
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

	err := repo.Create(context.Background(), &transactiondomain.Transaction{
		TransactionID:   "t1",
		AccountID:       "a1",
		OperationTypeID: 1,
		Amount:          decimal.NewFromInt(-10),
	})
	if err != nil {
		t.Fatal(err)
	}
}
