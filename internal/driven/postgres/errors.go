// Package postgres contiene los adaptadores driven sobre PostgreSQL.
package postgres

import (
	"errors"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"deepdive-api/internal/application/domain/errs"
)

func mapError(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return errs.ErrNotFound
	}

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23505": // unique_violation
			if strings.Contains(pgErr.ConstraintName, "uk_fish_name_site") {
				return errs.ErrDuplicateFish
			}
			return errs.ErrIntegrity
		case "23502", "23503", "23514":
			return errs.ErrIntegrity
		default:
			if strings.HasPrefix(pgErr.Code, "23") {
				return errs.ErrIntegrity
			}
			if pgErr.Code == "22P02" {
				return errs.ErrInvalidData
			}
		}
	}
	return err
}
