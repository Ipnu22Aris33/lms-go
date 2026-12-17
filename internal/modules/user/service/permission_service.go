package service

import (
	"context"

	"github.com/Ipnu22Aris33/lms-go/internal/modules/user/domain"
	"github.com/Ipnu22Aris33/lms-go/internal/modules/user/dto"
)

type PermissionService struct {
	repo domain.PermissionRepository
}

func NewPermissionService(repo domain.PermissionRepository) *PermissionService {
	return &PermissionService{repo: repo}
}

func (s *PermissionService) Create(ctx context.Context, req dto.CreatePermissionRequest) (*dto.PermissionResponse, error) {
	permission := &domain.Permission{
		Resource:    req.Resource,
		Action:      req.Action,
		Description: req.Description,
	}

	if err := s.repo.Create(ctx, permission); err != nil {
		return nil, err
	}


	return &dto.PermissionResponse{
		ID:          permission.ID,
		Resource:    string(permission.Resource),
		Action:      string(permission.Action),
		Description: permission.Description,
	}, nil
}
