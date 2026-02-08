package petrepository

type Dog struct {
	name  string
	age   int
	breed string
}

func NewDog(name string, age int, breed string) Dog {
	return Dog{name: name, age: age, breed: breed}
}

func (d Dog) GetName() string {
	return d.name
}

func (d Dog) GetAge() int {
	return d.age
}

func (d Dog) GetBreed() string {
	return d.breed
}
