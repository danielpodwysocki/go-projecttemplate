package petrepository

type DogRepository interface {
	GetAllDogs() (dogs []Dog, err error)
	GetDog(name string) (dog Dog, err error)
}

type CatRepository interface {
	GetAllCats() (cats []Cat, err error)
	GetCat(name string) (cat Cat, err error)
}
