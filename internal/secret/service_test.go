package secret

import (
	"testing"
	"time"

	"github.com/dmaksky/passy/internal/model"
	"github.com/dmaksky/passy/internal/errors"
)

type testStorage struct {
	entries map[string]*model.Secret
}

func (ts *testStorage) SaveSecret(secret *model.Secret) error {
	if _, ok := ts.entries[secret.Token]; ok {
		return errors.ErrTokenAlreadyExists
	}

	ts.entries[secret.Token] = secret
	return nil
}

func (t *testStorage) ConsumeByToken(token string, now time.Time) (*model.Secret, error) {
	s, ok := t.entries[token]
	if !ok {
		return nil, errors.ErrNotFound
	}

	if s.Expired(now) {
		return nil, errors.ErrExpired
	}

	if s.Viewed {
		return nil, errors.ErrAlreadyViewed
	}

	return s, nil
}

func prepareStorage(ts *testStorage, secrets []*model.Secret) {
	for _, secret := range secrets {
		ts.entries[secret.Token] = secret
	}
}

func TestCreateSecret(t *testing.T) {
	tests := []struct{
		name string
		ttl time.Duration
		content string
		want error
	}{
		{
			"Create secret with invalid TTL",
			-10 * time.Minute,
			"qwerty",
			errors.ErrInvalidTTL,
		},
		{
			"
		}
	}

	}
}

func TestSave(t *testing.T) {
	type Want struct {
		secret *model.Secret
		err error
	}

	now := time.Now().UTC()
	createAt := now
	expiredAt := createAt.Add(5 * time.Minute)

	tests := []struct{
		name string
		memoClosed bool
		initSecrets []*secret.Secret
		input *secret.Secret
		want Want
	}{
		{
			"Save to empty storage",
			false,
			[]*secret.Secret{},
			&secret.Secret{
				CreatedAt: createAt,
				ExpiredAt: expiredAt,
				Token: "1234",
				Content: "1234",
				Viewed: false,
			},
			Want{
				&secret.Secret{
					CreatedAt: createAt,
					ExpiredAt: expiredAt,
					Token: "1234",
					Content: "1234",
					Viewed: false,
				},
				nil,
			},
		},
		{
			"Save to storage different secrets with same token",
			false,
			[]*secret.Secret{
				{
					CreatedAt: createAt,
					ExpiredAt: expiredAt,
					Token: "1234",
					Content: "",
					Viewed: false,
				},
			},
			&secret.Secret{
				CreatedAt: createAt,
				ExpiredAt: expiredAt,
				Token: "1234",
				Content: "1234",
				Viewed: false,
			},
			Want{
				&secret.Secret{
					CreatedAt: createAt,
					ExpiredAt: expiredAt,
					Token: "1234",
					Content: "1234",
					Viewed: false,
				},
				nil,
			},
		},
		{
			"Save to closed storage",
			true,
			[]*secret.Secret{
				{
					CreatedAt: createAt,
					ExpiredAt: expiredAt,
					Token: "1234",
					Content: "1234",
					Viewed: false,
				},
			},
			&secret.Secret{
				CreatedAt: createAt,
				ExpiredAt: expiredAt,
				Token: "1234",
				Content: "1234",
				Viewed: false,
			},
			Want{
				&secret.Secret{
					CreatedAt: createAt,
					ExpiredAt: expiredAt,
					Token: "1234",
					Content: "1234",
					Viewed: false,
				},
				ErrClosed,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			memo := NewStorage()
			prepareStorage(memo, tt.initSecrets)
			if tt.memoClosed {
				memo.Close()
			}
			err := memo.Save(tt.input)
			secret := memo.entries[tt.input.Token]
			if err != tt.want.err ||
				(secret == nil) != (tt.want.secret == nil) ||
				(secret != nil && *secret != *tt.want.secret) {
				t.Errorf("Storage.Save(%v) = %v, stored secret: %v, want %v, %v",
					tt.input, err, secret, tt.want.err, tt.want.secret)
			}

			memo.Close()
		})
	}
}

func TestConsumeByToken(t *testing.T) {
	type Input struct {
		token string
		now time.Time
	}

	type Want struct {
		secret *secret.Secret
		err error
	}

	now := time.Now().UTC()
	createAt := now
	expiredAt := createAt.Add(5 * time.Minute)

	tests := []struct{
		name string
		memoClosed bool
		initSecrets []*secret.Secret
		input Input
		want Want
	}{
		{
			"Consume non-existent secret",
			false,
			[]*secret.Secret{},
			Input{
				"1234",
				now,
			},
			Want{
				nil,
				secret.ErrNotFound,
			},
		},
		{
			"Consume expired secret",
			false,
			[]*secret.Secret{
				{
					CreatedAt: createAt.Add(-1 * time.Hour),
					ExpiredAt: expiredAt.Add(-1 * time.Hour),
					Token: "1234",
					Content: "1234",
					Viewed: false,
				},
			},
			Input{
				"1234",
				now,
			},
			Want{
				nil,
				secret.ErrExpired,
			},
		},
		{
			"Consume already viewed secret",
			false,
			[]*secret.Secret{
				{
					CreatedAt: createAt,
					ExpiredAt: expiredAt,
					Token: "1234",
					Content: "1234",
					Viewed: true,
				},
			},
			Input{
				"1234",
				now,
			},
			Want{
				nil,
				secret.ErrAlreadyViewed,
			},
		},
		{
			"Correct consume",
			false,
			[]*secret.Secret{
				{
					CreatedAt: createAt,
					ExpiredAt: expiredAt,
					Token: "1234",
					Content: "1234",
					Viewed: false,
				},
			},
			Input{
				"1234",
				now,
			},
			Want{
				&secret.Secret{
					CreatedAt: createAt,
					ExpiredAt: expiredAt,
					Token: "1234",
					Content: "1234",
					Viewed: true,
				},
				nil,
			},
		},
		{
			"Consume from closed storage",
			true,
			[]*secret.Secret{
				{
					CreatedAt: createAt,
					ExpiredAt: expiredAt,
					Token: "1234",
					Content: "1234",
					Viewed: false,
				},
			},
			Input{
				"1234",
				now,
			},
			Want{
				nil,
				ErrClosed,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			memo := NewStorage()
			prepareStorage(memo, tt.initSecrets)
			if tt.memoClosed {
				memo.Close()
			}
			secret, err := memo.ConsumeByToken(tt.input.token, tt.input.now)
			if err != tt.want.err ||
				(secret == nil) != (tt.want.secret == nil) ||
				(secret != nil && *secret != *tt.want.secret) {
				t.Errorf("Storage.Save(%v) = %v, %v, want %v, %v",
					tt.input, secret, err,
					tt.want.secret, tt.want.err,
				)
			}
			memo.Close()
		})
	}
}

func TestConsumeByTokenTransitions(t *testing.T) {
	now := time.Now().UTC()

	sec := &secret.Secret{
		CreatedAt: now,
		ExpiredAt: now.Add(5 * time.Minute),
		Token: "1234",
		Content: "qwerty",
		Viewed: false,
	}

	t.Run("consume twice returns already viewed on second call", func(t *testing.T) {
		memo := NewStorage()
		defer memo.Close()

		prepareStorage(memo, []*secret.Secret{sec})

		got, err := memo.ConsumeByToken(sec.Token, now)
		if err != nil || got == nil || got.Content != sec.Content {
			t.Errorf("first ConsumebyToken() value: %v, error: %v, want: %v, %v",
				got, err, sec, nil,
			)
		}
		got, err = memo.ConsumeByToken(sec.Token, now)
		if err != secret.ErrAlreadyViewed{
			t.Errorf("second ConsumeByToken() error = %v, want %v", err, secret.ErrAlreadyViewed)
		}
	})

	sec = &secret.Secret{
		CreatedAt: now.Add(-2 * time.Hour),
		ExpiredAt: now.Add(-1 * time.Hour),
		Token: "1234",
		Content: "qwerty",
		Viewed: false,
	}

	t.Run("expired secret becomes not found after first consume attempt", func(t *testing.T) {
		memo := NewStorage()
		defer memo.Close()

		prepareStorage(memo, []*secret.Secret{sec})
		got, err := memo.ConsumeByToken(sec.Token, now)
		if err == nil || got != nil {
			t.Errorf("first ConsumebyToken() value: %v, error: %v, want: %v, %v",
				got, err, nil, secret.ErrExpired,
			)
		}
		got, err = memo.ConsumeByToken(sec.Token, now)
		if err != secret.ErrNotFound{
			t.Errorf("second ConsumeByToken() error = %v, want %v", err, secret.ErrNotFound)
		}

	})
}
