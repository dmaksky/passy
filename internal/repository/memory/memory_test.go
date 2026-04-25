package memory

import (
	"testing"
	"time"

	"github.com/dmaksky/passy/internal/secret"
)

func prepareStorage(memo *MemoryStorage, secrets []*secret.Secret) {
	for _, secret := range secrets {
		memo.entries[secret.Token] = secret
	}
}

func TestSave(t *testing.T) {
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
					Content: "First",
					Viewed: false,
				},
			},
			&secret.Secret{
				CreatedAt: createAt,
				ExpiredAt: expiredAt,
				Token: "1234",
				Content: "Second",
				Viewed: false,
			},
			Want{
				&secret.Secret{
					CreatedAt: createAt,
					ExpiredAt: expiredAt,
					Token: "1234",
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
				ErrMemoryStorageClosed,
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

			var secretGetVal, secretWantVal, secretInputVal secret.Secret

			err := memo.SaveSecret(tt.input)
			secret := memo.entries[tt.input.Token]

			if secret != nil {
				secretGetVal = *secret
			}

			if tt.want.secret != nil {
				secretWantVal = *tt.want.secret
			}

			if tt.input != nil {
				secretInputVal = *tt.input
			}

			if err != tt.want.err ||
				(secret == nil) != (tt.want.secret == nil) ||
				(secretGetVal != secretWantVal) {
				t.Errorf("Storage.Save(%v) = %v, stored secret: %v, want %v, %v",
					secretInputVal, err, secretGetVal, tt.want.err, secretWantVal)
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
				ErrMemoryStorageClosed,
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

			var secretGetVal, secretWantVal secret.Secret
			secret, err := memo.ConsumeByToken(tt.input.token, tt.input.now)
			if secret != nil {
				secretGetVal = *secret
			}

			if tt.want.secret != nil {
				secretWantVal = *tt.want.secret
			}

			if err != tt.want.err ||
				(secret == nil) != (tt.want.secret == nil) ||
				(secret != nil && *secret != *tt.want.secret) {
				t.Errorf("Storage.ConsumeByToken(%v) = %v, %v, want %v, %v",
					tt.input, secretGetVal, err,
					secretWantVal, tt.want.err,
				)
			}
			memo.Close()
		})
	}
}
