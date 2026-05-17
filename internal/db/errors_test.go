package db

import (
	"errors"
	"testing"

	"github.com/go-sql-driver/mysql"
	apperrors "visa/internal/errors"
	"gorm.io/gorm"
)

func TestMapDBError_DuplicateMySQL(t *testing.T) {
	err := &mysql.MySQLError{Number: 1062, Message: "Duplicate entry"}
	got := mapDBError(err)
	if !errors.Is(got, apperrors.ErrConflict) {
		t.Fatalf("got %v want conflict", got)
	}
}

func TestMapDBError_DuplicateGORM(t *testing.T) {
	got := mapDBError(gorm.ErrDuplicatedKey)
	if !errors.Is(got, apperrors.ErrConflict) {
		t.Fatalf("got %v want conflict", got)
	}
}
