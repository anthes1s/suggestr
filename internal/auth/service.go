package auth

type AuthService struct {
}

func newService() (*AuthService, error) {
	return &AuthService{}, nil
}
