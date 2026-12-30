package accounts

import "time"

type User struct {
	ID           int64
	Name         string
	Email        string
	PasswordHash string `json:"-"`
	Role         string
	Bio          string
	AvatarPath   *string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}
