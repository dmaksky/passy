package memory

import (
	"errors"
)

var (
	ErrClosed = errors.New("memory storage was closed")
	ErrNilSecret = errors.New("nil secret")
)
