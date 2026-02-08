package petrepository

type MockCatRepository struct {
}

func (r MockCatRepository) GetAllCats() ([]Cat, error) {
	cats := []Cat{
		NewCat("Whiskers", 2, true),
		NewCat("Luna", 4, false),
	}
	return cats, nil
}

func (r MockCatRepository) GetCat(name string) (Cat, error) {
	cats, _ := r.GetAllCats()
	for _, cat := range cats {
		if cat.GetName() == name {
			return cat, nil
		}
	}
	return Cat{}, nil
}
