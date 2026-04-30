package main

import (
	"log"
	"net/http"

	"github.com/dmaksky/passy/internal/repository/memory"
	"github.com/dmaksky/passy/internal/secret"
	"github.com/dmaksky/passy/internal/web"
)

func main() {
	repo := memory.NewMemoryStorage()
	defer repo.Close()
	srv := secret.NewService(repo)
	h := web.NewHandler(srv, nil)
	mux := http.NewServeMux()
	staticHandler := http.StripPrefix("/static/", http.FileServer(http.Dir("static")))
	mux.Handle("GET /static/", staticHandler)
	mux.Handle("HEAD /static/", staticHandler)
	h.RegisterRoutes(mux)
	log.Println("listening on :8080")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatal(err)
	}
}
