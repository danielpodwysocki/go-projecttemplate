package petrepository

type Cat struct {
	name   string
	age    int
	indoor bool
}

func NewCat(name string, age int, indoor bool) Cat {
	return Cat{name: name, age: age, indoor: indoor}
}

func (c Cat) GetName() string {
	return c.name
}

func (c Cat) GetAge() int {
	return c.age
}

func (c Cat) IsIndoor() bool {
	return c.indoor
}
