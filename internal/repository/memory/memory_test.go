package memory

import (
	"testing"
	"time"
	"errors"

	"github.com/dmaksky/passy/internal/secret"
)

func prepareStorage(memo *MemoryStorage, secrets []*secret.Secret) {
	for _, secret := range secrets {
		memo.entries[secret.Token] = secret
	}
}

func TestSaveSecret(t *testing.T) {
	type Want struct {
		secret *secret.Secret
		err error
	}

	now := time.Now().UTC()
	ttl := 5 * time.Minute
	token := "1234"

	tests := []struct{
		name string
		memoClosed bool
		initSecrets []*secret.Secret
		token string
		input *secret.Secret
		want Want
	}{
		{
			"Save to empty storage",
			false,
			[]*secret.Secret{},
			token,
			&secret.Secret{
				CreatedAt: now,
				ExpiredAt: now.Add(ttl),
				Token: token,
				Content: "1234",
				Viewed: false,
			},
			Want{
				&secret.Secret{
					CreatedAt: now,
					ExpiredAt: now.Add(ttl),
					Token: token,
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
					CreatedAt: now,
					ExpiredAt: now.Add(ttl),
					Token: token,
					Content: "First",
					Viewed: false,
				},
			},
			token,
			&secret.Secret{
				CreatedAt: now,
				ExpiredAt: now.Add(ttl),
				Token: token,
				Content: "Second",
				Viewed: false,
			},
			Want{
				&secret.Secret{
					CreatedAt: now,
					ExpiredAt: now.Add(ttl),
					Token: token,
					Content: "First",
					Viewed: false,
				},
				secret.ErrTokenAlreadyExists,
			},
		},
		{
			"Save to closed storage",
			true,
			[]*secret.Secret{
				{
					CreatedAt: now,
					ExpiredAt: now.Add(ttl),
					Token: "qwerty123",
					Content: "1234",
					Viewed: false,
				},
			},
			token,
			&secret.Secret{
				CreatedAt: now,
				ExpiredAt: now.Add(ttl),
				Token: token,
				Content: "1234",
				Viewed: false,
			},
			Want{
				nil,
				ErrClosed,
			},
		},
		{
			"Save nil secret",
			true,
			[]*secret.Secret{
				{
					CreatedAt: now,
					ExpiredAt: now.Add(ttl),
					Token: "qwerty123",
					Content: "1234",
					Viewed: false,
				},
			},
			token,
			nil,
			Want{
				nil,
				ErrNilSecret,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			memo := NewMemoryStorage()
			prepareStorage(memo, tt.initSecrets)
			if tt.memoClosed {
				memo.Close()
			}

			err := memo.SaveSecret(tt.input)
			secret := memo.entries[token]

			if !errors.Is(err, tt.want.err) ||
				(secret == nil) != (tt.want.secret == nil) ||
				((secret != nil) && (*secret != *tt.want.secret)) {
				t.Errorf("Storage.Save(%v) = %v, stored secret: %v, want %v, %v",
					tt.input, err, secret, tt.want.err, tt.want.secret)
			}

			memo.Close()
		})
	}
}

func TestConsumeSecretByToken(t *testing.T) {
	type Input struct {
		token string
		now time.Time
	}

	type Want struct {
		secret *secret.Secret
		err error
	}

	now := time.Now().UTC()
	ttl := 5 * time.Minute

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
					CreatedAt: now.Add(-1 * time.Hour),
					ExpiredAt: now.Add(-1 * time.Hour + ttl),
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
					CreatedAt: now,
					ExpiredAt: now.Add(ttl),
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
					CreatedAt: now,
					ExpiredAt: now.Add(ttl),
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
					CreatedAt: now,
					ExpiredAt: now.Add(ttl),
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
					CreatedAt: now,
					ExpiredAt: now.Add(ttl),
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
			memo := NewMemoryStorage()
			prepareStorage(memo, tt.initSecrets)
			if tt.memoClosed {
				memo.Close()
			}

			secret, err := memo.ConsumeSecretByToken(tt.input.token, tt.input.now)

			if !errors.Is(err, tt.want.err) ||
				(secret == nil) != (tt.want.secret == nil) ||
				(secret != nil && (*secret != *tt.want.secret)) {
				t.Errorf("Storage.ConsumeSecretByToken(%v) = %v, %v, want %v, %v",
					tt.input, secret, err,
					tt.want.secret, tt.want.err,
				)
			}
			memo.Close()
		})
	}
}

func TestSecretTransitions(t *testing.T) {
	type Input struct {
		token string
		now   time.Time
	}
	type Want struct {
		secrets []*secret.Secret
		errors  []error
	}

	now := time.Now().UTC()
	ttl := 5 * time.Minute
	token := "qwerty123"

	tests := []struct {
		name        string
		initSecrets []*secret.Secret
		input       Input
		want        Want
	}{
		{
			"Consume not expired secret",
			[]*secret.Secret{
				{
					CreatedAt: now,
					ExpiredAt: now.Add(ttl),
					Token:     token,
					Content:   "1234",
					Viewed:    false,
				},
			},
			Input{
				token,
				now,
			},
			Want{
				[]*secret.Secret{
					{
						CreatedAt: now,
						ExpiredAt: now.Add(ttl),
						Token:     token,
						Content:   "1234",
						Viewed:    true,
					},
					nil,
				},
				[]error{
					nil,
					secret.ErrAlreadyViewed,
				},
			},
		},
		{
			"Consume expired secret",
			[]*secret.Secret{
				{
					CreatedAt: now.Add(-1 * time.Hour),
					ExpiredAt: now.Add(-1*time.Hour + ttl),
					Token:     token,
					Content:   "1234",
					Viewed:    false,
				},
			},
			Input{
				token,
				now,
			},
			Want{
				[]*secret.Secret{
					nil,
					nil,
				},
				[]error{
					secret.ErrExpired,
					secret.ErrNotFound,
				},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			memo := NewMemoryStorage()
			prepareStorage(memo, tt.initSecrets)

			for i := range 2 {
				secret, err := memo.ConsumeSecretByToken(tt.input.token, tt.input.now)
				if !errors.Is(err, tt.want.errors[i]) ||
					(secret == nil) != (tt.want.secrets[i] == nil) ||
					(secret != nil && (*secret != *tt.want.secrets[i])) {
					t.Errorf("%d. Storage.ConsumeSecretByToken(%v) = %v, %v, want %v, %v",
						i, tt.input.token, secret, err,
						tt.want.secrets[i], tt.want.errors[i],
					)
				}
			}
			memo.Close()
		})
	}
}
