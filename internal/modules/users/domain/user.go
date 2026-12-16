package domain

import "time"

type User struct {
	ID        string
	Name      string
	Email     string
	Password  string
	Status    string
	CreatedAt time.Time
	UpdatedAt time.Time
}
