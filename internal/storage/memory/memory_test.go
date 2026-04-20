package memory

import (
	"testing"
	"time"

	"github.com/dmaksky/passy/internal/secret"
)

func prepareMemo(m *Storage, secrets []*secret.Secret) {
	for _, secret := range secrets {
		m.entries[secret.Token] = secret
	}
}

func TestSave(t *testing.T) {
	tests := []struct{
		memoClosed bool
		initSecrets []*secret.Secret
		input *secret.Secret
		want error
	}{
		{
			false,
			[]*secret.Secret{},
			&secret.Secret{
				CreatedAt: time.Now().UTC(),
				ExpiredAt: time.Now().UTC().Add(5 * time.Minute),
				Token: "1234",
				Content: "1234",
				Viewed: false,
			},
			nil,
		},
		{
			false,
			[]*secret.Secret{
				&secret.Secret{
					CreatedAt: time.Now().UTC(),
					ExpiredAt: time.Now().UTC().Add(5 * time.Minute),
					Token: "1234",
					Content: "1234",
					Viewed: false,
				},
			},
			&secret.Secret{
				CreatedAt: time.Now().UTC(),
				ExpiredAt: time.Now().UTC().Add(5 * time.Minute),
				Token: "1234",
				Content: "1234",
				Viewed: true,
			},
			nil,
		},
		{
			true,
			[]*secret.Secret{
				&secret.Secret{
					CreatedAt: time.Now().UTC(),
					ExpiredAt: time.Now().UTC().Add(5 * time.Minute),
					Token: "1234",
					Content: "1234",
					Viewed: false,
				},
			},
			&secret.Secret{
				CreatedAt: time.Now().UTC(),
				ExpiredAt: time.Now().UTC().Add(5 * time.Minute),
				Token: "1234",
				Content: "1234",
				Viewed: true,
			},
			ErrClosed,
		},
	}
	for _, test := range tests {
		memo := NewStorage()
		prepareMemo(memo, test.initSecrets)
		if test.memoClosed {
			memo.Close()
		}
		err := memo.Save(test.input)
		if err != test.want {
			t.Errorf("Storage.Save(%v) = %v, want %v", test.input, err, test.want)
		}
		memo.Close()
	}
}
