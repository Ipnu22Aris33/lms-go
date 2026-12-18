package postgres

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Ipnu22Aris33/lms-go/internal/modules/user/domain"
	"github.com/Ipnu22Aris33/lms-go/internal/shared/postgres"
)

type PermissionRepository struct{ db *pgxpool.Pool }

var _ domain.PermissionRepository = (*PermissionRepository)(nil)

func NewPermissionRepository(db *pgxpool.Pool) *PermissionRepository {
	return &PermissionRepository{db: db}
}

func (r *PermissionRepository) Create(ctx context.Context, permission *domain.Permission) error {
	query := `
		INSERT INTO permissions (resource, action, description)
	 	VALUES
			($1, $2, $3)
		RETURNING id, created_at, updated_at
	`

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
		return postgres.HandlePostgresError(err)
	}

	return nil
}
