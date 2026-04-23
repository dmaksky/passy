package secret

import (
	"time"
	"crypto/rand"
	"encoding/base64"
	"fmt"

	"github.com/dmaksky/passy/internal/model"
	"github.com/dmaksky/passy/internal/errors"
)

const (
	secretTokenLen = 32
)

type Service struct {
	repo Repository
	now func()
	newToken func()
}

func NewService(repo Repository) *Service {
	if repo == nil {
		panic("secret.NewService: nil repository")
	}
	return &Service{repo: repo}
}

func (s *Service) CreateSecret(ttl time.Duration, content string) (string, error) {
	token, err := generateToken()

	if err != nil {
		return "", fmt.Errorf("create secret: %w", err)
	}

	now := time.Now().UTC()

	secret := &model.Secret{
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
	secret, err := s.repo.ConsumeSecretByToken(token, time.Now().UTC())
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
	if validateTTL(ttl) {
		return errors.ErrInvalidTTL
	}

	return nil
}

func validateTTL(ttl time.Duration) bool {
	if ttl <= 0 {
		return false
	}
	return true
}
