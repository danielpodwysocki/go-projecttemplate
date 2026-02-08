package petservice

import (
	petrepository "github.com/danielpodwysocki/go-projecttemplate/internal/repositories/PetRepository"
)

// here we implement the service - all business logic goes here.
// The struct methods of models defined in repositories intentionally should avoid it and just help with managing the struct state.

// Notice that ALL external API calls are done through a pointer to a repository.
// This means we can expect 100% test coverage, no exceptions ever - we simply pass mock repositories

func GetAllPets(dogRepo petrepository.DogRepository, catRepo petrepository.CatRepository) ([]petrepository.Pet, error) {
	var pets []petrepository.Pet

	dogs, err := dogRepo.GetAllDogs()
	if err != nil {
		return nil, err
	}
	for _, dog := range dogs {
		pets = append(pets, dog)
	}

	cats, err := catRepo.GetAllCats()
	if err != nil {
		return nil, err
	}
	for _, cat := range cats {
		pets = append(pets, cat)
	}

	return pets, nil
}

func FindPetByName(name string, dogRepo petrepository.DogRepository, catRepo petrepository.CatRepository) (petrepository.Pet, error) {
	dog, err := dogRepo.GetDog(name)
	if err != nil {
		return nil, err
	}
	if dog.GetName() != "" {
		return dog, nil
	}

	cat, err := catRepo.GetCat(name)
	if err != nil {
		return nil, err
	}
	if cat.GetName() != "" {
		return cat, nil
	}

	return nil, nil
}
