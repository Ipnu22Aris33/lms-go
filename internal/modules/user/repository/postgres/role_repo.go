package postgres

import (
	"context"

	"github.com/Ipnu22Aris33/lms-go/internal/modules/user/domain"
	"github.com/Ipnu22Aris33/lms-go/internal/shared"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type RoleRepo struct {
	db *pgxpool.Pool
}

func NewRoleRepo(db *pgxpool.Pool) *RoleRepo {
	return &RoleRepo{db: db}
}

var _ domain.RoleRepository = (*RoleRepo)(nil)

func (r *RoleRepo) FindByID(ctx context.Context, id string) (*domain.Role, error) {
	query := `
	SELECT id, code, description, created_at, updated_at
 	FROM roles
  	WHERE id= $1 AND deleted_at IS NULL`

	role := &domain.Role{}

	err := r.db.QueryRow(ctx, query, id).Scan(
		&role.ID,
		&role.Code,
		&role.Description,
		&role.CreatedAt,
		&role.UpdatedAt)

	if err != nil {
		return nil, shared.HandlePostgresError(err)
	}

	return role, nil
}

func (r *RoleRepo) FindByCode(ctx context.Context, code string) (*domain.Role, error) {
	query := `
	SELECT id, code, description, created_at, updated_at
 	FROM roles
  	WHERE code= $1 AND deleted_at IS NULL`

	role := &domain.Role{}

	err := r.db.QueryRow(ctx, query, code).Scan(
		&role.ID,
		&role.Code,
		&role.Description,
		&role.CreatedAt,
		&role.UpdatedAt)

	if err != nil {
		return nil, shared.HandlePostgresError(err)
	}

	return role, nil
}

func (r *RoleRepo) FindAll(ctx context.Context) ([]domain.Role, error) {
	query := `
	SELECT id, code, description, created_at, updated_at
	FROM roles
	WHERE deleted_at IS NULL
	ORDER BY created_at DESC
	`

	rows, err := r.db.Query(ctx, query)

	if err != nil {
		return nil, shared.HandlePostgresError(err)
	}

	return shared.PostgresCollectRows(rows, func(row pgx.CollectableRow) (domain.Role, error) {
		var role domain.Role

		err := row.Scan(
			&role.ID,
			&role.Code,
			&role.Description,
			&role.CreatedAt,
			&role.UpdatedAt,
		)

		return role, err
	})

}
