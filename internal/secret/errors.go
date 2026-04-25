package secret

import (
	"errors"
)

var (
	ErrNotFound = errors.New("secret not found")
	ErrExpired = errors.New("secret expired")
	ErrAlreadyViewed = errors.New("secret already viewed")
	ErrTokenAlreadyExists = errors.New("token already exists")
	ErrInvalidTTL = errors.New("invalid ttl")
)
