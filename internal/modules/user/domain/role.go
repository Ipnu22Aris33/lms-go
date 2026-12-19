package domain

import "time"

type Role struct {
	ID          string
	Code        string
	Description string
	Permission  []Permission
	CreatedAt   time.Time
	UpdatedAt   time.Time
	DeletedAt   *time.Time
}
