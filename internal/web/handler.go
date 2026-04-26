package web

import (
	"errors"
	"html/template"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/dmaksky/passy/internal/secret"
	"github.com/dmaksky/passy/templates"
)

type service interface {
	CreateSecret(ttl time.Duration, content string) (*secret.Secret, error)
	RevealSecret(token string) (*secret.Secret, error)
}

type handler struct {
	srv service
	baseURL *url.URL
}

type errorViewData struct {
	Title string
	Message string
}

func NewHandler(srv service, baseURL *url.URL) *handler {
	return &handler{srv: srv, baseURL: baseURL}
}

func (h *handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /{$}", h.handleIndex)
	mux.HandleFunc("POST /secret", h.handleCreateSecret)
	mux.HandleFunc("GET /secret/{token}", h.handleSecretPage)
	mux.HandleFunc("POST /secret/{token}/reveal", h.handleRevealSecret)
	mux.HandleFunc("POST /secret/{token}/burn", h.handleBurnSecret)
}

func (h *handler) buildSecretURL(r *http.Request, token string) string {
	var u url.URL

	escToken := url.PathEscape(token)
	if h.baseURL != nil {
		u = *h.baseURL.JoinPath("secret", escToken)
		return u.String()
	}

	var scheme string

	if r.TLS != nil {
		scheme = "https"
	} else {
		scheme = "http"
	}

	u = url.URL{
		Scheme: scheme,
		Host:   r.Host,
	}
	u = *u.JoinPath("secret", escToken)
	return u.String()
}

// returns whole html-page
func (h *handler) handleIndex(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	if _, err := io.WriteString(w, templates.Index); err != nil {
		http.Error(w, "failed to render index page", http.StatusInternalServerError)
	}
}

//returns the HTML code modified in htmx-target
func (h *handler) handleCreateSecret(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		h.handleErrorForHTMX(w, "failed to parse form")
		return
	}

	content := r.FormValue("content")
	secondsDur, err := strconv.Atoi(r.FormValue("ttl"))
	if err != nil {
		h.handleErrorForHTMX(w, "invalid ttl")
		return
	}
	ttl := time.Duration(secondsDur) * time.Second

	sec, err := h.srv.CreateSecret(ttl, content)
	if err != nil {
		switch {
		case errors.Is(err, secret.ErrInvalidTTL):
			h.handleErrorForHTMX(w, "invalid ttl")
		default:
			h.handleErrorForHTMX(w, "failed to create secret")
		}
		return
	}

	type newSecretViewData struct {
		URL       string
		CreatedAt string
		ExpiredAt string
	}

	data := newSecretViewData{
		URL:       h.buildSecretURL(r, sec.Token),
		CreatedAt: sec.CreatedAt.Format(time.RFC1123),
		ExpiredAt: sec.ExpiredAt.Format(time.RFC1123),
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	t := template.Must(template.New("new_secret").Parse(templates.NewSecret))
	t.Execute(w, data)
}

// returns whole html-page
func (h *handler) handleSecretPage(w http.ResponseWriter, r *http.Request) {
	token := r.PathValue("token")
	if token == "" {
		http.Error(w, "missing token", http.StatusBadRequest)
		return
	}

	type secretPageViewData struct {
		Token string
	}

	data := secretPageViewData{Token: token}

	t := template.Must(template.New("secret_page").Parse(templates.SecretPage))

	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	if err := t.Execute(w, data); err != nil {
		http.Error(w, "failed to render response", http.StatusInternalServerError)
		return
	}
}

//returns the HTML code modified in htmx-target
func (h *handler) handleRevealSecret(w http.ResponseWriter, r *http.Request) {
	token := r.PathValue("token")
	if token == "" {
		h.handleErrorForHTMX(w, "missing token")
		return
	}

	sec, err := h.srv.RevealSecret(token)

	if err != nil {
		message := "We couldn't reveal this secret. Please try again."

		switch {
		case errors.Is(err, secret.ErrNotFound):
			message = "This secret could not be found or has already been removed"
		case errors.Is(err, secret.ErrExpired):
			message = "This secret has expired and can no longer be revealed"
		case errors.Is(err, secret.ErrAlreadyViewed):
			message = "This secret was already revealed and cannot be viewed again"
		}

		h.handleErrorForHTMX(w, message)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	type revealedSecretViewData struct {
		Content   string
	}

	data := revealedSecretViewData{
		Content:   sec.Content,
	}

	t := template.Must(template.New("revealed_secret").Parse(templates.RevealedSecret))
	t.Execute(w, data)
}

func (h *handler) handleBurnSecret(w http.ResponseWriter, r *http.Request) {
}

func (h *handler) handleErrorForHTMX(w http.ResponseWriter, errMsg string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	data := &errorViewData{Message: errMsg}
	t := template.Must(template.New("error").Parse(templates.Error))
	t.Execute(w, data)
}
