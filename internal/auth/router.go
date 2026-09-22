package auth

import (
	"fmt"

	"github.com/gin-gonic/gin"
)

type AuthRouter struct {
	Group      *gin.RouterGroup
	Handler    *AuthHandler
	Service    *AuthService
	Repository *AuthRepository
}

func New(s *gin.RouterGroup) (*AuthRouter, error) {
	videos := s.Group("/videos")

	repository, err := newRepository()
	if err != nil {
		return nil, fmt.Errorf("error occurred when initializing VideosRepository: %w", err)
	}

	service, err := newService()
	if err != nil {
		return nil, fmt.Errorf("error occurred when initializing VideosService: %w", err)
	}

	handler, err := newHandler(service)
	if err != nil {
		return nil, fmt.Errorf("error occurred when initializing VideosRouter: %w", err)
	}

	return &AuthRouter{
		Group:      videos,
		Repository: repository,
		Handler:    handler,
		Service:    service,
	}, nil
}

func (vr *AuthRouter) Register() error {
	return nil
}
