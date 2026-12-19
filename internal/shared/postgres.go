package shared

import (
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func HandlePostgresError(err error) error {
	if err == nil {
		return nil
	}

	if errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("%w: %v", ErrNotFound, err)
	}

	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) {
		return err
	}

	switch pgErr.Code {
	case "23505":
		return fmt.Errorf("%w: %v", ErrAlreadyExists, err)
	case "23503":
		return fmt.Errorf("%w: %v", ErrRelatedData, err)
	case "23502", "23514":
		return fmt.Errorf("%w: %v", ErrInvalidInput, err)
	default:
		return err
	}
}

func PostgresCollectRows[T any](rows pgx.Rows, scan func(pgx.CollectableRow) (T, error)) ([]T, error) {
	defer rows.Close()

	data := make([]T, 0)

	for rows.Next() {
		item, err := scan(rows)
		if err != nil {
			return nil, HandlePostgresError(err)
		}

		data = append(data, item)
	}

	if err := rows.Err(); err != nil {
		return nil, HandlePostgresError(err)
	}

	return data, nil
}
