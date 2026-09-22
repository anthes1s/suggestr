package auth

type AuthRepository struct {
}

func newRepository() (*AuthRepository, error) {
	return &AuthRepository{}, nil
}
