package db

import (
	"errors"

	"github.com/go-sql-driver/mysql"
	apperrors "visa/internal/errors"
	"gorm.io/gorm"
)

// MapError translates driver/GORM errors into domain errors.
func MapError(err error) error {
	return mapDBError(err)
}

// mapDBError translates driver/GORM errors into domain errors.
func mapDBError(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return apperrors.ErrConflict
	}
	var mysqlErr *mysql.MySQLError
	if errors.As(err, &mysqlErr) && mysqlErr.Number == 1062 {
		return apperrors.ErrConflict
	}
	return err
}
