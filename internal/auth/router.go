package auth

import (
	"github.com/gin-gonic/gin"

	"github.com/anthes1s/suggestr/internal/database"
	"github.com/anthes1s/suggestr/package/cache"
	"github.com/anthes1s/suggestr/package/hasher"
)

type Router struct {
	group      *gin.RouterGroup
	handler    *handler
	Service    *service
	repository *repository
}

func New(s *gin.RouterGroup, db *database.Database, hasher *hasher.Hasher, cache *cache.Cache) (*Router, error) {
	auth := s.Group("/auth")

	repository := new(repository{
		database: db,
	})

	service := new(service{
		repository: repository,
		hasher:     hasher,
		cache:      cache,
	})

	handler := new(handler{
		service: service,
	})

	return &Router{
		group:      auth,
		repository: repository,
		handler:    handler,
		Service:    service,
	}, nil
}

func (r *Router) Register() error {
	r.group.POST("signin", r.handler.SignIn)
	r.group.POST("signup", r.handler.SignUp)
	return nil
}
