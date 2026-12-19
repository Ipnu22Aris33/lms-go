package service

import (
	"context"

	"github.com/Ipnu22Aris33/lms-go/internal/modules/user/domain"
	"github.com/Ipnu22Aris33/lms-go/internal/modules/user/dto"
)

type RoleService struct {
	repo domain.RoleRepository
}

func NewRoleService(repo domain.RoleRepository) *RoleService {
	return &RoleService{repo: repo}
}

func (r *RoleService) FindByID(ctx context.Context, id string) (*dto.RoleResponse, error) {
	role, err := r.repo.FindByID(ctx, id)

	if err != nil {
		return nil, err
	}

	response := &dto.RoleResponse{
		ID:          role.ID,
		Code:        role.Code,
		Description: role.Description,
		CreatedAt:   role.CreatedAt,
		UpdatedAt:   role.UpdatedAt,
	}

	return response, nil
}

func (r *RoleService) FindByCode(ctx context.Context, code string) (*dto.RoleResponse, error) {
	role, err := r.repo.FindByCode(ctx, code)

	if err != nil {
		return nil, err
	}

	response := &dto.RoleResponse{
		ID:          role.ID,
		Code:        role.Code,
		Description: role.Description,
		CreatedAt:   role.CreatedAt,
		UpdatedAt:   role.UpdatedAt,
	}

	return response, nil
}

func (r *RoleService) FindAll(ctx context.Context) ([]dto.RoleResponse, error) {
	roles, err := r.repo.FindAll(ctx)

	if err != nil {
		return nil, err
	}

	response := make([]dto.RoleResponse, 0, len(roles))

	for _, role := range roles {
		response = append(response, dto.RoleResponse{
			ID:          role.ID,
			Code:        role.Code,
			Description: role.Description,
			CreatedAt:   role.CreatedAt,
			UpdatedAt:   role.UpdatedAt,
		})
	}

	return response, nil
}
