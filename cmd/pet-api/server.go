package main

import (
	"net/http"

	petrepository "github.com/danielpodwysocki/go-projecttemplate/internal/repositories/PetRepository"
)

func NewServer(dogRepo petrepository.DogRepository, catRepo petrepository.CatRepository) http.Handler {
	mux := http.NewServeMux()
	addRoutes(mux, dogRepo, catRepo)
	return corsMiddleware(mux)
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
