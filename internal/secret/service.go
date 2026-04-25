package secret

import (
	"time"
	"crypto/rand"
	"encoding/base64"
	"fmt"
)

const (
	secretTokenLen = 32
)

type Service struct {
	repo Repository
	now func() time.Time
	newToken func() (string, error)

}

func NewService(repo Repository) *Service {
	if repo == nil {
		panic("secret.NewService: nil repository")
	}
	return &Service{
		repo: repo,
		now: func() time.Time { return time.Now().UTC() },
		newToken: generateToken,
	}
}

func (s *Service) CreateSecret(ttl time.Duration, content string) (string, error) {
	if err := validateCreateSecret(ttl, content); err != nil {
		return "", fmt.Errorf("create secret: %w", err)
	}

	token, err := s.newToken()

	if err != nil {
		return "", fmt.Errorf("create secret: %w", err)
	}


	now := s.now()

	secret := &Secret{
		Token: token,
		ExpiredAt: now.Add(ttl),
		CreatedAt: now,
		Content: content,
		Viewed: false,
	}

	if err = s.repo.SaveSecret(secret); err != nil {
		return "", fmt.Errorf("create secret: %w", err)
	}

	return token, nil
}

func (s *Service) RevealSecret(token string) (string, error) {
	secret, err := s.repo.ConsumeSecretByToken(token, s.now())
	if err != nil {
		return "", fmt.Errorf("reveal secret: %w", err)
	}

	return secret.Content, nil
}

func generateToken() (string, error) {
	b := make([]byte, secretTokenLen)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("create token: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func validateCreateSecret(ttl time.Duration, content string) error {
	if !validateTTL(ttl) {
		return ErrInvalidTTL
	}

	return nil
}

func validateTTL(ttl time.Duration) bool {
	if ttl <= 0 {
		return false
	}
	return true
}
