package auth

import (
	"fmt"

	"github.com/anthes1s/suggestr/internal/database"
	"github.com/gin-gonic/gin"
)

type AuthRouter struct {
	Group      *gin.RouterGroup
	Handler    *AuthHandler
	Service    *AuthService
	Repository *AuthRepository
}

func New(s *gin.RouterGroup, db *database.Database) (*AuthRouter, error) {
	auth := s.Group("/auth")

	repository, err := newRepository(db)
	if err != nil {
		return nil, fmt.Errorf("error occurred when initializing AuthRepository: %w", err)
	}

	service, err := newService()
	if err != nil {
		return nil, fmt.Errorf("error occurred when initializing AuthService: %w", err)
	}

	handler, err := newHandler(service)
	if err != nil {
		return nil, fmt.Errorf("error occurred when initializing AuthHandler: %w", err)
	}

	return &AuthRouter{
		Group:      auth,
		Repository: repository,
		Handler:    handler,
		Service:    service,
	}, nil
}

func (vr *AuthRouter) Register() error {
	vr.Group.POST("", vr.Handler.SignIn)
	return nil
}
