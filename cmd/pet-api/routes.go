// Routes for the pet-api service.
package main

import (
	"net/http"

	petrepository "github.com/danielpodwysocki/go-projecttemplate/internal/repositories/PetRepository"
)

func addRoutes(mux *http.ServeMux, dogRepo petrepository.DogRepository, catRepo petrepository.CatRepository) {
	mux.Handle("GET /healthz", handleHealthz())
	mux.Handle("GET /pets/{name}", handleGetPetByName(dogRepo, catRepo))
	mux.Handle("GET /pets", handleGetAllPets(dogRepo, catRepo))
	mux.Handle("GET /", http.NotFoundHandler())
}
