package secret

import (
	"errors"
	"testing"
	"time"
)

var (
	ErrStorage = errors.New("storage error")
	ErrTokenCreation = errors.New("token creation error")
)

type testStorage struct {
	secret *Secret
	token string
	now time.Time
	err error
}

func (ts *testStorage) SaveSecret(secret *Secret) error {
	ts.secret = secret
	return ts.err
}

func (ts *testStorage) ConsumeSecretByToken(token string, now time.Time) (*Secret, error) {
	ts.token = token
	ts.now = now
	return ts.secret, ts.err
}

func getNowFunc(t time.Time) func() time.Time {
	return func() time.Time {
		return t
	}
}

func getNewTokenFunc(token string, err error) func() (string, error) {
	return func() (string, error) {
		return token, err
	}
}

func TestSecretExpired(t *testing.T) {
	now := time.Now().UTC()
	createAt := now
	expiredAt := createAt.Add(5 * time.Minute)

	tests := []struct {
		name string
		secret Secret
		want bool
	}{
		{
			"Expired secret",
			Secret{
				CreatedAt: createAt.Add(-1 * time.Hour),
				ExpiredAt: expiredAt.Add(-1 * time.Hour),
				Token:     "qwerty",
				Content:   "First",
				Viewed:    false,
			},
			true,
		},
		{
			"Not-expired secret",
			Secret{
				CreatedAt: createAt,
				ExpiredAt: expiredAt,
				Token:     "qwerty",
				Content:   "First",
				Viewed:    false,
			},
			false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := tt.secret.Expired(now)
			if tt.want != e {
				t.Errorf("Secret.Expired(%s) = %t, want %t",
					now, e, tt.want)
			}
		})
	}
}

func TestCreateSecret(t *testing.T) {
	type Input struct {
		ttl     time.Duration
		content string
	}
	type Want struct {
		secret *Secret
		err   error
	}

	token := "test token"
	now := time.Now().UTC()
	ttl := 5 * time.Minute

	tests := []struct {
		name        string
		repo *testStorage
		input       Input
		want        Want
		now func() time.Time
		newToken func() (string, error)
	}{
		{
			"Create secret with invalid TTL",
			&testStorage{},
			Input{
				ttl: -10 * time.Minute,
				content: "qwerty",
			},
			Want{
				err: ErrInvalidTTL,
				secret: nil,
			},
			getNowFunc(now),
			getNewTokenFunc(token, nil),
		},
		{
			"Create secret with already saved token",
			&testStorage{
				err: ErrTokenAlreadyExists,
			},
			Input{
				ttl: ttl,
				content: "qwerty",
			},
			Want{
				err: ErrTokenAlreadyExists,
				secret: nil,
			},
			getNowFunc(now),
			getNewTokenFunc(token, nil),
		},
		{
			"Storage error",
			&testStorage{
				err: ErrStorage,
			},
			Input{
				ttl: ttl,
				content: "qwerty",
			},
			Want{
				err: ErrStorage,
				secret: nil,
			},
			getNowFunc(now),
			getNewTokenFunc(token, nil),
		},
		{
			"Successfully save secret",
			&testStorage{},
			Input{
				ttl: ttl,
				content: "qwerty",
			},
			Want{
				err: nil,
				secret: &Secret{
					CreatedAt: now,
					ExpiredAt: now.Add(ttl),
					Token:     token,
					Content:   "qwerty",
					Viewed:    false,
				},
			},
			getNowFunc(now),
			getNewTokenFunc(token, nil),
		},
		{
			"Token generation error",
			&testStorage{},
			Input{
				ttl: ttl,
				content: "qwerty",
			},
			Want{
				err: ErrTokenCreation,
				secret: nil,
			},
			getNowFunc(now),
			getNewTokenFunc(token, ErrTokenCreation),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			serv := NewService(tt.repo)
			serv.now = tt.now
			serv.newToken = tt.newToken

			secret, err := serv.CreateSecret(tt.input.ttl, tt.input.content)

			if (secret == nil) != (tt.want.secret == nil) ||
				((secret != nil) && (*secret != *tt.want.secret)) ||
				!errors.Is(err, tt.want.err) {
				t.Errorf("Service.CreateSecret(%s, %s) = %v, %s, want: %v, %s",
					tt.input.ttl, tt.input.content,
					secret, err,
					tt.want.secret, tt.want.err,
				)
			}
		})
	}
}

func TestRevealSecret(t *testing.T) {
	type Want struct {
		secret *Secret
		now time.Time
		err   error
	}

	token := "test token"
	now := time.Now().UTC()
	ttl := 5 * time.Minute

	tests := []struct {
		name        string
		repo *testStorage
		token       string
		want        Want
		now func() time.Time
		newToken func() (string, error)
	}{
		{
			"Successfully reveal secret",
			&testStorage{
				secret: &Secret{
					CreatedAt: now,
					ExpiredAt: now.Add(ttl),
					Token:     token,
					Content:   "qwerty",
					Viewed:    false,
				},
			},
			token,
			Want{
				now: now,
				secret: &Secret{
					CreatedAt: now,
					ExpiredAt: now.Add(ttl),
					Token:     token,
					Content:   "qwerty",
					Viewed:    false,
				},
				err: nil,
			},
			getNowFunc(now),
			getNewTokenFunc(token, nil),
		},
		{
			"Storage error",
			&testStorage{
				secret: &Secret{
					CreatedAt: now,
					ExpiredAt: now.Add(ttl),
					Token:     token,
					Content:   "qwerty",
					Viewed:    false,
				},
				err: ErrExpired,
			},
			token,
			Want{
				now: now,
				secret: nil,
				err: ErrExpired,
			},
			getNowFunc(now),
			getNewTokenFunc(token, nil),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			serv := NewService(tt.repo)
			serv.now = tt.now
			serv.newToken = tt.newToken

			secret, err := serv.RevealSecret(tt.token)

			if (secret == nil) != (tt.want.secret == nil) ||
				((secret != nil) && (*secret != *tt.want.secret)) ||
				!errors.Is(err, tt.want.err) {
				t.Errorf("Service.RevealSecret(%s) = %v, %s, want: %v, %s",
					tt.token,
					secret, err,
					tt.want.secret, tt.want.err,
				)
			}

			if !tt.repo.now.Equal(tt.want.now) || tt.repo.token != tt.token {
			t.Errorf("Service.RevealSecret(%s): passed now: %s, token: %s; storage get: %s, %s",
				tt.token, tt.repo.now, tt.repo.token,
				tt.want.now, tt.token)
			}
		})
	}
}
