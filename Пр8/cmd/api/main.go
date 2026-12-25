package main

import (
	"log"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"

	"example.com/pz8-mongo/internal/db"
	"example.com/pz8-mongo/internal/notes"
)

func main() {
	addr := getenv("HTTP_ADDR", ":8080")

	// In-memory аналог коллекции MongoDB (см. примечание в README.md).
	store := db.NewMemoryStore[notes.Note]()
	repo := notes.NewRepo(store)
	h := notes.NewHandler(repo)

	r := chi.NewRouter()
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})
	r.Mount("/api/v1/notes", h.Routes())

	log.Println("listening on", addr)
	log.Fatal(http.ListenAndServe(addr, r))
}

func getenv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
