package secret

import (
	"time"
)

type Secret struct {
	ExpiredAt time.Time
	CreatedAt time.Time
	Token string
	Content string
	Viewed bool
}

func (s *Secret) Expired(now time.Time) bool {
	return now.After(s.ExpiredAt)
}
