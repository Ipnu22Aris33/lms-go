package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/Ipnu22Aris33/lms-go/internal/modules/user/domain"
)

type PermissionRepository struct {
	db *pgxpool.Pool
}

func NewPermissionRepository(db *pgxpool.Pool) *PermissionRepository {
	return &PermissionRepository{db: db}
}

func (r *PermissionRepository) Create(ctx context.Context, permission *domain.Permission) error {
	query := `INSERT INTO permissions (resource, action, description) VALUES ($1, $2, $3) RETURNING id, created_at, updated_at`

	err := r.db.QueryRow(
		ctx,
		query,
		permission.Resource,
		permission.Action,
		permission.Description,
	).Scan(
		&permission.ID,
		&permission.CreatedAt,
		&permission.UpdatedAt,
	)

 if err != nil {
        var pgErr *pgconn.PgError

        if errors.As(err, &pgErr) {
            switch pgErr.Code {
            case "23505":
                return errors.New("permission already exists")
            case "23503":
                return errors.New("related data not found")
            }
        }

        return err
    }

    return nil
}
