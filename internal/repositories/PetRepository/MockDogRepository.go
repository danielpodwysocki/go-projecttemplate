package petrepository

type MockDogRepository struct {
}

func (r MockDogRepository) GetAllDogs() ([]Dog, error) {
	dogs := []Dog{
		NewDog("Rex", 3, "German Shepherd"),
		NewDog("Buddy", 5, "Labrador"),
	}
	return dogs, nil
}

func (r MockDogRepository) GetDog(name string) (Dog, error) {
	dogs, _ := r.GetAllDogs()
	for _, dog := range dogs {
		if dog.GetName() == name {
			return dog, nil
		}
	}
	return Dog{}, nil
}
