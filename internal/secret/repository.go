package secret

import (
	"time"

	"github.com/dmaksky/passy/internal/model"
)

type Repository interface {
	// Save secret in storage
	SaveSecret(s *model.Secret) error
	/* Get secret atomically
	1. Find secret
	2. Check expiration time
	3. Mark as used/delete
	4. Return secret or domain error
	*/
	ConsumeSecretByToken(token string, now time.Time) (*model.Secret, error)
}
