package postgres

import (
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgconn"
)

func HandlePostgresError(err error) error {
	var pgErr *pgconn.PgError

	if !errors.As(err, &pgErr) {
		return err
	}

	switch pgErr.Code {
	case "23505":
		return fmt.Errorf("Data Already Exist: %w", err)
	case "23503":
		return fmt.Errorf("related data not found: %w", err)
	case "23502":
		return fmt.Errorf("required field is missing: %w", err)
	case "23514":
		return fmt.Errorf("constraint violation: %w", err)
	default:
		return err

	}
}
