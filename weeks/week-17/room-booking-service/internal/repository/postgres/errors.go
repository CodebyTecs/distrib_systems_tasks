package postgres

import (
	"database/sql"
	"errors"

	"github.com/lib/pq"
)

func isUniqueViolation(err error) bool {
	var pgErr *pq.Error
	if !errors.As(err, &pgErr) {
		return false
	}
	return string(pgErr.Code) == "23505"
}

func pgConstraintName(err error) string {
	var pgErr *pq.Error
	if !errors.As(err, &pgErr) {
		return ""
	}
	return pgErr.Constraint
}

func isNoRows(err error) bool {
	return errors.Is(err, sql.ErrNoRows)
}
