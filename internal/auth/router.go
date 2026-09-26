package auth

import (
	"fmt"

	"github.com/gin-gonic/gin"

	"github.com/anthes1s/suggestr/internal/cache"
	"github.com/anthes1s/suggestr/internal/database"
	"github.com/anthes1s/suggestr/internal/hasher"
)

type Router struct {
	Group      *gin.RouterGroup
	Handler    *Handler
	Service    *Service
	Repository *Repository
}

func New(s *gin.RouterGroup, db *database.Database, hasher *hasher.Hasher, cache *cache.Cache) (*Router, error) {
	auth := s.Group("/auth")

	repository, err := newRepository(db)
	if err != nil {
		return nil, fmt.Errorf("error occurred when initializing auth Repository: %w", err)
	}

	service, err := newService(repository, hasher, cache)
	if err != nil {
		return nil, fmt.Errorf("error occurred when initializing auth Service: %w", err)
	}

	handler, err := newHandler(service)
	if err != nil {
		return nil, fmt.Errorf("error occurred when initializing auth Handler: %w", err)
	}

	return &Router{
		Group:      auth,
		Repository: repository,
		Handler:    handler,
		Service:    service,
	}, nil
}

func (vr *Router) Register() error {
	vr.Group.POST("signin", vr.Handler.SignIn)
	vr.Group.POST("signup", vr.Handler.SignUp)
	return nil
}
