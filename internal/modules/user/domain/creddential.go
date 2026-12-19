package domain

import "time"

type Credential struct {
	ID           string
	UserID       string
	PasswordHash string
	CreatedAt    time.Time
	UpatedAt     time.Time
}
