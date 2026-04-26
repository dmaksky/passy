package web

import (
	"io"
	"net/http"
	"net/url"
	"net/http/httptest"
	"strings"
	"testing"
	"strconv"
	"time"
	"fmt"

	"github.com/dmaksky/passy/internal/secret"
)

type testService struct {
	secret *secret.Secret
	err error
}

func (s *testService) CreateSecret(ttl time.Duration, content string) (*secret.Secret, error) {
	return s.secret, s.err
}

func (s *testService) RevealSecret(token string) (*secret.Secret, error) {
	return s.secret, s.err
}

func TestHandleIndex(t *testing.T) {
	type Want struct {
		headers map[string]string
		body []string
		status int
	}

	tests := []struct{
		name string
		req string
		want Want
	}{
		{
			name: "Get main page",
			req: "/",
			want: Want{
				headers: map[string]string{
					"Content-Type": "text/html",
				},
				body: []string{
					"hx-post=\"/secret\"",
					"<h2>Create secret</h2>",
				},
				status: http.StatusOK,
			},
		},
		{
			name: "Get non-existent page",
			req: "/alksdjf",
			want: Want{
				status: http.StatusNotFound,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := NewHandler(&testService{}, nil)
			mux := http.NewServeMux()
			h.RegisterRoutes(mux)

			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, tt.req, nil)

			mux.ServeHTTP(rec, req)

			res := rec.Result()
			defer res.Body.Close()
			b, _ := io.ReadAll(res.Body)
			body := string(b)

			if res.StatusCode != tt.want.status {
				t.Errorf("GET %q: status = %d, want: %d", tt.req, res.StatusCode, tt.want.status)
			}

			for h, val := range tt.want.headers {
				if ct := res.Header.Get(h); !strings.Contains(ct, val) {
					t.Errorf("%q = %q, want %q", h, ct, val)
				}
			}

			for _, s := range tt.want.body {
				if !strings.Contains(body, s) {
					t.Errorf("body missing: %s; body=%q", s, body)
				}
			}
		})
	}
}

func TestHandleCreateSecret(t *testing.T) {
	type Input struct {
		ttl string
		content string
	}

	type Want struct {
		headers map[string]string
		body []string
		status int
	}

	content := "qwerty"
	now := time.Now().UTC()
	ttlSec := 3600
	ttl := time.Duration(ttlSec) * time.Second

	tests := []struct{
		name string
		srv *testService
		input Input
		req string
		want Want
	}{
		{
			name: "Create secret",
			srv: &testService{
				secret: &secret.Secret{
					Token: "abc",
					ExpiredAt: now,
					CreatedAt: now.Add(ttl),
				},
				err: nil,
			},
			input: Input{
				ttl: strconv.Itoa(ttlSec),
				content: content,
			},
			req: "/secret",
			want: Want{
				headers: map[string]string{
					"Content-Type": "text/html",
				},
				body: []string{
					"Url:",
					"/secret/abc",
				},
				status: http.StatusOK,
			},
		},
		{
			name: "Invalid ttl",
			srv: &testService{
				secret: &secret.Secret{
					Token: "abc",
					ExpiredAt: now,
					CreatedAt: now.Add(ttl),
				},
				err: nil,
			},
			input: Input{
				ttl: "alsdjf",
				content: content,
			},
			req: "/secret",
			want: Want{
				headers: map[string]string{
					"Content-Type": "text/html",
				},
				body: []string{
					"Error",
					"invalid ttl",
				},
				status: http.StatusOK,
			},
		},
		{
			name: "Server internal error",
			srv: &testService{
				secret: nil,
				err: fmt.Errorf("server error"),
			},
			input: Input{
				ttl: strconv.Itoa(ttlSec),
				content: content,
			},
			req: "/secret",
			want: Want{
				headers: map[string]string{
					"Content-Type": "text/html",
				},
				body: []string{
					"Error",
					"failed to create secret",
				},
				status: http.StatusOK,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := NewHandler(tt.srv, nil)
			mux := http.NewServeMux()
			h.RegisterRoutes(mux)

			form := url.Values{}
			form.Set("content", tt.input.content)
			form.Set("ttl", tt.input.ttl)

			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodPost, tt.req, strings.NewReader(form.Encode()))
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

			mux.ServeHTTP(rec, req)

			res := rec.Result()
			defer res.Body.Close()
			b, _ := io.ReadAll(res.Body)
			body := string(b)

			if res.StatusCode != tt.want.status {
				t.Errorf("GET %q: status = %d, want: %d", tt.req, res.StatusCode, tt.want.status)
			}

			for h, val := range tt.want.headers {
				if ct := res.Header.Get(h); !strings.Contains(ct, val) {
					t.Errorf("%q = %q, want %q", h, ct, val)
				}
			}

			for _, s := range tt.want.body {
				if !strings.Contains(body, s) {
					t.Errorf("body missing: %s; body=%q", s, body)
				}
			}
		})
	}
}

func TestHandleSecretPage(t *testing.T) {
	type Want struct {
		headers map[string]string
		body []string
		status int
	}

	tests := []struct{
		name string
		req string
		want Want
	}{
		{
			name: "Get secret page",
			req: "/secret/abc",
			want: Want{
				headers: map[string]string{
					"Content-Type": "text/html",
				},
				body: []string{
					"/secret/abc/reveal",
				},
				status: http.StatusOK,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := NewHandler(&testService{}, nil)
			mux := http.NewServeMux()
			h.RegisterRoutes(mux)

			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, tt.req, nil)

			mux.ServeHTTP(rec, req)

			res := rec.Result()
			defer res.Body.Close()
			b, _ := io.ReadAll(res.Body)
			body := string(b)

			if res.StatusCode != tt.want.status {
				t.Errorf("GET %q: status = %d, want: %d", tt.req, res.StatusCode, tt.want.status)
			}

			for h, val := range tt.want.headers {
				if ct := res.Header.Get(h); !strings.Contains(ct, val) {
					t.Errorf("%q = %q, want %q", h, ct, val)
				}
			}

			for _, s := range tt.want.body {
				if !strings.Contains(body, s) {
					t.Errorf("body missing: %s; body=%q", s, body)
				}
			}
		})
	}
}

func TestHandleRevealSecret(t *testing.T) {
	type Want struct {
		headers map[string]string
		body []string
		status int
	}

	content := "qwerty"
	now := time.Now().UTC()
	ttlSec := 3600
	ttl := time.Duration(ttlSec) * time.Second

	tests := []struct{
		name string
		srv *testService
		token string
		req string
		want Want
	}{
		{
			name: "Reveal secret",
			srv: &testService{
				secret: &secret.Secret{
					Token: "abc",
					ExpiredAt: now,
					CreatedAt: now.Add(ttl),
					Content: content,
				},
				err: nil,
			},
			token: "abc",
			req: "/secret/abc/reveal",
			want: Want{
				headers: map[string]string{
					"Content-Type": "text/html",
				},
				body: []string{
					"Secret revealed",
					content,
				},
				status: http.StatusOK,
			},
		},
		{
			name: "Reveal expired secret",
			srv: &testService{
				secret: nil,
				err: secret.ErrExpired,
			},
			token: "abc",
			req: "/secret/abc/reveal",
			want: Want{
				headers: map[string]string{
					"Content-Type": "text/html",
				},
				body: []string{
					"Error",
					"This secret has expired and can no longer be revealed",
				},
				status: http.StatusOK,
			},
		},
		{
			name: "Reveal already viewed secret",
			srv: &testService{
				secret: nil,
				err: secret.ErrAlreadyViewed,
			},
			token: "abc",
			req: "/secret/abc/reveal",
			want: Want{
				headers: map[string]string{
					"Content-Type": "text/html",
				},
				body: []string{
					"Error",
					"This secret was already revealed and cannot be viewed again",
				},
				status: http.StatusOK,
			},
		},
		{
			name: "Reveal non-existent secret",
			srv: &testService{
				secret: nil,
				err: secret.ErrNotFound,
			},
			token: "abc",
			req: "/secret/abc/reveal",
			want: Want{
				headers: map[string]string{
					"Content-Type": "text/html",
				},
				body: []string{
					"Error",
					"This secret could not be found or has already been removed",
				},
				status: http.StatusOK,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := NewHandler(tt.srv, nil)
			mux := http.NewServeMux()
			h.RegisterRoutes(mux)

			form := url.Values{}

			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodPost, tt.req, strings.NewReader(form.Encode()))

			mux.ServeHTTP(rec, req)

			res := rec.Result()
			defer res.Body.Close()
			b, _ := io.ReadAll(res.Body)
			body := string(b)

			if res.StatusCode != tt.want.status {
				t.Errorf("GET %q: status = %d, want: %d", tt.req, res.StatusCode, tt.want.status)
			}

			for h, val := range tt.want.headers {
				if ct := res.Header.Get(h); !strings.Contains(ct, val) {
					t.Errorf("%q = %q, want %q", h, ct, val)
				}
			}

			for _, s := range tt.want.body {
				if !strings.Contains(body, s) {
					t.Errorf("body missing: %s; body=%q", s, body)
				}
			}
		})
	}
}
