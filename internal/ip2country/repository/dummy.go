package repository

type dummyRepository struct{}

func NewDummyRepository() *dummyRepository {
	return &dummyRepository{}
}

func (r *dummyRepository) FindCountry(ip string) (Location, error) {
	return Location{}, ErrNotFound
}
