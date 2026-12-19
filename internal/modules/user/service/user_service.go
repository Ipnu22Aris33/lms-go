package service

import (
	// "context"

	"github.com/Ipnu22Aris33/lms-go/internal/modules/user/domain"
	// "github.com/Ipnu22Aris33/lms-go/internal/modules/user/dto"
)

type UserService struct {
	repo domain.UserRepository
}

func NewUserService(repo domain.UserRepository) *UserService {
	return &UserService{repo: repo}
}

// func (s *UserService) FindByID(ctx context.Context, id string) (*dto.UserResponse, error) {
	
// }