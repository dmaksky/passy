package secret

import (
	"errors"
	"testing"
	"time"
)

type testStorage struct {
	entries map[string]*Secret
}

func (ts *testStorage) SaveSecret(secret *Secret) error {
	if _, ok := ts.entries[secret.Token]; ok {
		return ErrTokenAlreadyExists
	}

	ts.entries[secret.Token] = secret
	return nil
}

func (t *testStorage) ConsumeSecretByToken(token string, now time.Time) (*Secret, error) {
	s, ok := t.entries[token]
	if !ok {
		return nil, ErrNotFound
	}

	if s.Expired(now) {
		return nil, ErrExpired
	}

	if s.Viewed {
		return nil, ErrAlreadyViewed
	}

	s.Viewed = true
	return s, nil
}

func newTestStorage() *testStorage {
	return &testStorage{entries: make(map[string]*Secret)}
}

func prepareStorage(ts *testStorage, secrets []*Secret) {
	for _, secret := range secrets {
		ts.entries[secret.Token] = secret
	}
}

func getNowFunc(t time.Time) func() time.Time {
	return func() time.Time {
		return t
	}
}

func getNewTokenFunc(token string) func() (string, error) {
	return func() (string, error) {
		return token, nil
	}
}

func TestCreateSecret(t *testing.T) {
	type Input struct {
		ttl     time.Duration
		content string
	}
	type Want struct {
		token string
		err   error
	}

	token := "test token"
	now := time.Now().UTC()
	createAt := now
	expiredAt := createAt.Add(5 * time.Minute)

	tests := []struct {
		name        string
		initSecrets []*Secret
		input       Input
		want        Want
	}{
		{
			"Create secret with invalid TTL",
			[]*Secret{
				{
					CreatedAt: createAt,
					ExpiredAt: expiredAt,
					Token:     token,
					Content:   "First",
					Viewed:    false,
				},
			},
			Input{
				-10 * time.Minute,
				"qwerty",
			},
			Want{
				"",
				ErrInvalidTTL,
			},
		},
		{
			"Create secret with already saved token",
			[]*Secret{
				{
					CreatedAt: createAt,
					ExpiredAt: expiredAt,
					Token:     token,
					Content:   "First",
					Viewed:    false,
				},
			},
			Input{
				10 * time.Minute,
				"qwerty",
			},
			Want{
				"",
				ErrTokenAlreadyExists,
			},
		},
		{
			"Successfull token creation",
			[]*Secret{
				{
					CreatedAt: createAt,
					ExpiredAt: expiredAt,
					Token:     "1234",
					Content:   "First",
					Viewed:    false,
				},
			},
			Input{
				10 * time.Minute,
				"qwerty",
			},
			Want{
				token,
				nil,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newTestStorage()
			serv := NewService(repo)
			serv.now = getNowFunc(time.Now())
			serv.newToken = getNewTokenFunc(token)

			prepareStorage(repo, tt.initSecrets)

			token, err := serv.CreateSecret(tt.input.ttl, tt.input.content)

			if token != tt.want.token || !errors.Is(err, tt.want.err) {
				t.Errorf("Service.CreateToken(%s, %s) = %s, %s, want: %s, %s",
					tt.input.ttl, tt.input.content,
					token, err,
					tt.want.token, tt.want.err,
				)
			}
		})
	}
}

func TestRevealSecret(t *testing.T) {
	type Want struct {
		content string
		err   error
	}

	token := "test token"
	now := time.Now().UTC()
	createAt := now
	expiredAt := createAt.Add(5 * time.Minute)

	tests := []struct {
		name        string
		initSecrets []*Secret
		token       string
		want        Want
	}{
		{
			"Reveal expired secret",
			[]*Secret{
				{
					CreatedAt: createAt.Add(-1 * time.Hour),
					ExpiredAt: expiredAt.Add(-1 * time.Hour),
					Token:     token,
					Content:   "First",
					Viewed:    false,
				},
			},
			token,
			Want{
				"",
				ErrExpired,
			},
		},
		{
			"Reveal already viewed secret",
			[]*Secret{
				{
					CreatedAt: createAt,
					ExpiredAt: expiredAt,
					Token:     token,
					Content:   "First",
					Viewed:    true,
				},
			},
			token,
			Want{
				"",
				ErrAlreadyViewed,
			},
		},
		{
			"Use non-existent token",
			[]*Secret{
				{
					CreatedAt: createAt,
					ExpiredAt: expiredAt,
					Token:     token,
					Content:   "First",
					Viewed:    false,
				},
			},
			"12345",
			Want{
				"",
				ErrNotFound,
			},
		},
		{
			"Successfully get secret content",
			[]*Secret{
				{
					CreatedAt: createAt,
					ExpiredAt: expiredAt,
					Token:     token,
					Content:   "First",
					Viewed:    false,
				},
			},
			token,
			Want{
				"First",
				nil,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newTestStorage()
			serv := NewService(repo)
			serv.now = getNowFunc(time.Now())
			serv.newToken = getNewTokenFunc(token)

			prepareStorage(repo, tt.initSecrets)

			content, err := serv.RevealSecret(tt.token)

			if content != tt.want.content || !errors.Is(err, tt.want.err) {
				t.Errorf("Service.RevealSecret(%s) = %s, %s, want: %s, %s",
					tt.token,
					content, err,
					tt.want.content, tt.want.err,
				)
			}
		})
	}
}
