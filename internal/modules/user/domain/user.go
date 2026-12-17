package domain

import "time"

type UserStatus string

const (
	UserActive    UserStatus = "active"
	UserInactive  UserStatus = "inactive"
	UserSuspended UserStatus = "suspended"
)

type User struct {
	ID        string
	Name      string
	Email     string
	Password  string
	Status    UserStatus
	RoleID    string
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt *time.Time
}
