package postgres

import (
	"context"

	"github.com/Ipnu22Aris33/lms-go/internal/modules/user/domain"
	"github.com/jackc/pgx/v5/pgxpool"
)

type UserRepository struct{ db *pgxpool.Pool }

var _ domain.UserRepository = (*UserRepository)(nil)

func NewUserRepository(db *pgxpool.Pool) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) Create(ctx context.Context, user *domain.User) error {
	return nil
}

// func (r *UserRepository) FindByID(ctx context.Context, id string) (*domain.User, error) {

// }
