package secret

import (
	"time"
	"crypto/rand"
	"encoding/base64"
	"fmt"

	"github.com/dmaksky/passy/internal/model"
)

const (
	secretTokenLen = 32
)

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) CreateSecret(ttl time.Duration, content string) (string, error) {
	token, err := createToken()
	if err != nil {
		return "", err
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
		return "", err
	}

	return token, nil
}

func (s *Service) RevealSecret(token string) (string, error) {
	secret, err := s.repo.ConsumeSecretByToken(token, time.Now().UTC())
	if err != nil {
		return "", err
	}

	return secret.Content, nil
}

func createToken() (string, error) {
	b := make([]byte, secretTokenLen)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("create token: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}
