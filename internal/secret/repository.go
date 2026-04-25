package secret

import (
	"time"
)

type Repository interface {
	// Save secret in storage
	SaveSecret(secret *Secret) error
	/* Get secret atomically
	1. Find secret
	2. Check expiration time
	3. Mark as used/delete
	4. Return secret or domain error
	*/
	ConsumeSecretByToken(token string, now time.Time) (*Secret, error)
}
