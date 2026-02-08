package main

import (
	"net/http"

	petrepository "github.com/danielpodwysocki/go-projecttemplate/internal/repositories/PetRepository"
	petservice "github.com/danielpodwysocki/go-projecttemplate/internal/services/PetService"
)

func handleHealthz() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		encode(w, r, http.StatusOK, map[string]string{"status": "ok"})
	})
}

func handleGetAllPets(dogRepo petrepository.DogRepository, catRepo petrepository.CatRepository) http.Handler {
	type petResponse struct {
		Name string `json:"name"`
		Age  int    `json:"age"`
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		pets, err := petservice.GetAllPets(dogRepo, catRepo)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		resp := make([]petResponse, len(pets))
		for i, p := range pets {
			resp[i] = petResponse{Name: p.GetName(), Age: p.GetAge()}
		}
		encode(w, r, http.StatusOK, resp)
	})
}

func handleGetPetByName(dogRepo petrepository.DogRepository, catRepo petrepository.CatRepository) http.Handler {
	type petResponse struct {
		Name string `json:"name"`
		Age  int    `json:"age"`
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := r.PathValue("name")

		pet, err := petservice.FindPetByName(name, dogRepo, catRepo)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if pet == nil {
			http.Error(w, "pet not found", http.StatusNotFound)
			return
		}

		encode(w, r, http.StatusOK, petResponse{Name: pet.GetName(), Age: pet.GetAge()})
	})
}
