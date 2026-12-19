package postgres

import (
	"context"

	"github.com/Ipnu22Aris33/lms-go/internal/modules/user/domain"
	"github.com/Ipnu22Aris33/lms-go/internal/shared"
	"github.com/jackc/pgx/v5/pgxpool"
)

type UserRepo struct{ db *pgxpool.Pool }

var _ domain.UserRepository = (*UserRepo)(nil)

func NewUserRepository(db *pgxpool.Pool) *UserRepo {
	return &UserRepo{db: db}
}

func (r *UserRepo) FindByID(ctx context.Context, id string) (*domain.User, error) {
	query := `
	SELECT id, name, email, role_id
	FROM users
	WHERE id = $1 AND deleted_at IS NULL
	`

	user := &domain.User{}

	err := r.db.QueryRow(ctx, query, id).Scan(
		&user.ID,
		&user.Email,
		&user.RoleID,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if err != nil {
		return nil, shared.HandlePostgresError(err)
	}

	return user, nil
}

func (r *UserRepo) FindByEmail(ctx context.Context, email string) (*domain.User, error) {
	query := `
	SELECT id, name, email, role_id
	FROM users
	WHERE email = $1 AND deleted_at IS NULL
	`

	user := &domain.User{}

	err := r.db.QueryRow(ctx, query, email).Scan(
		&user.ID,
		&user.Email,
		&user.RoleID,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if err != nil {
		return nil, shared.HandlePostgresError(err)
	}

	return user, nil
}
