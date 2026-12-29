package model

import "time"

type Role string

const (
	RoleLibrarian Role = "librarian"
	RoleReader    Role = "reader"
)

type User struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	Username  string    `json:"username"`
	Role      Role      `json:"role"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (u *User) Validate() error {
	if u.Name == "" || u.Username == "" {
		return ErrInvalid
	}
	if u.Role != RoleLibrarian && u.Role != RoleReader {
		return ErrInvalid
	}
	return nil
}