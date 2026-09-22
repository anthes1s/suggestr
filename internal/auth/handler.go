package auth

type AuthHandler struct {
	Service *AuthService
}

func newHandler(as *AuthService) (*AuthHandler, error) {
	return &AuthHandler{
		Service: as,
	}, nil
}
