package dto

import (
	"time"

	"github.com/Ipnu22Aris33/lms-go/internal/modules/user/domain"
)


type RoleResponse struct {
	ID          string
	Code        string
	Description string
	Permissions []domain.Permission
	CreatedAt   time.Time
	UpdatedAt   time.Time
}
