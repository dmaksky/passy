package secret

import (
	"errors"
)

var (
	ErrNotFound = errors.New("secret not found")
	ErrExpired = errors.New("secret expired")
	ErrAlreadyViewed = errors.New("secret already viewed")
)
