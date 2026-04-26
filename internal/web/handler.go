package web

import (
	"io"
	"net/http"
	"net/url"
	"strconv"
	"time"
	"errors"
	"html/template"

	"github.com/dmaksky/passy/internal/secret"
	"github.com/dmaksky/passy/templates"
)

type handler struct {
	service *secret.Service
	baseURL *url.URL
}

func NewHandler(service *secret.Service) *handler {
	return &handler{service: service}
}

func (h *handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /", h.handleIndex)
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
		Host: r.Host,
	}
	u = *u.JoinPath("secret", escToken)
	return u.String()
}

func (h *handler) handleIndex(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	if _, err := io.WriteString(w, templates.Index); err != nil {
		http.Error(w, "failed to render index page", http.StatusInternalServerError)
	}
}

func (h *handler) handleCreateSecret(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "failed to parse form", http.StatusBadRequest)
		return
	}

	content := r.FormValue("content")
	secondsDur, err := strconv.Atoi(r.FormValue("ttl"))
	if err != nil {
		http.Error(w, "invalid ttl", http.StatusBadRequest)
		return
	}
	ttl := time.Duration(secondsDur) * time.Second

	sec, err := h.service.CreateSecret(ttl, content)
	if err != nil {
		switch {
		case errors.Is(err, secret.ErrInvalidTTL):
			http.Error(w, "invalid ttl", http.StatusBadRequest)
		default:
			http.Error(w, "failed to create secret", http.StatusInternalServerError)
		}
		return
	}

	type newSecretViewData struct {
		URL string
		CreatedAt string
		ExpiredAt string
	}

	data := newSecretViewData{
		URL: h.buildSecretURL(r, sec.Token),
		CreatedAt: sec.CreatedAt.Format(time.RFC1123),
		ExpiredAt: sec.ExpiredAt.Format(time.RFC1123),
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	t := template.Must(template.New("newsecret").Parse(templates.NewSecret))
	if err := t.Execute(w, data); err != nil {
		http.Error(w, "failed to render response", http.StatusInternalServerError)
		return
	}
}


func (h *handler) handleSecretPage(w http.ResponseWriter, r *http.Request) {

}

func (h *handler) handleRevealSecret(w http.ResponseWriter, r *http.Request) {

}

func (h *handler) handleBurnSecret(w http.ResponseWriter, r *http.Request) {

}
