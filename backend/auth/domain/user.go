package domain

import "errors"

var (
	ErrUsernameTaken = errors.New("username is already taken")
	ErrUserNotFound  = errors.New("user not found")
	ErrSession       = errors.New("refresh session is invalid or expired")
)

type Identity struct {
	ID       string
	Username string
}

type User struct {
	Identity
	PasswordHash string
}
