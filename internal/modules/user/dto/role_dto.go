package dto

import (
	"time"

	"github.com/Ipnu22Aris33/lms-go/internal/modules/user/domain"
)

type RoleResponse struct {
	ID          string              `json:"id"`
	Code        string              `json:"code"`
	Description string              `json:"description"`
	Permissions []domain.Permission `json:"permissions"`
	CreatedAt   time.Time           `json:"created_at"`
	UpdatedAt   time.Time           `json:"updated_at"`
}
