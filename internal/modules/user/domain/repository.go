package domain

import "context"

type UserRepository interface {
	Create(ctx context.Context, user *User) error
	// FindById(ctx context.Context, id string) (*User, error)
	// FindByEmail(ctx context.Context, email string) (*User, error)
	// FindAll(ctx context.Context) (*User, error)
	// Update(ctx context.Context, user *User) error
	// Delete(ctx context.Context, id string) error
}

type RoleRepository interface {
	Create(ctx context.Context, role *Role) error
	FindById(ctx context.Context, id string) (*Role, error)
	FindAll(ctx context.Context) (*Role, error)
	Update(ctx context.Context, role *Role) error
	Delete(ctx context.Context, id string) error
}

type PermissionRepository interface {
	Create(ctx context.Context, permission *Permission) error
	// FindById(ctx context.Context, id string) (*User, error)
	// FindAll(ctx context.Context) (*Permission, error)
	// Update(ctx context.Context, permission *Permission) error
	// Delete(ctx context.Context, id string) error
}

type RolePermissionRepository interface {
	assign(ctx context.Context, roleID string, permissionsIDs []string) error
	remove(ctx context.Context, roleID string, permissionsIDs []string) error
	findByRoleID(ctx context.Context, roleID string) ([]Permission, error)
}
