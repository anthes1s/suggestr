package auth

import (
	"github.com/gin-gonic/gin"

	"github.com/anthes1s/suggestr/internal/database"
	"github.com/anthes1s/suggestr/package/cache"
	"github.com/anthes1s/suggestr/package/hasher"
)

type Router struct {
	Group      *gin.RouterGroup
	Handler    *Handler
	Service    *Service
	Repository *Repository
}

func New(s *gin.RouterGroup, db *database.Database, hasher *hasher.Hasher, cache *cache.Cache) (*Router, error) {
	auth := s.Group("/auth")

	repository := new(Repository{
		Database: db,
	})

	service := new(Service{
		Repository: repository,
		Hasher:     hasher,
		Cache:      cache,
	})

	handler := new(Handler{
		Service: service,
	})

	return &Router{
		Group:      auth,
		Repository: repository,
		Handler:    handler,
		Service:    service,
	}, nil
}

func (r *Router) Register() error {
	r.Group.POST("/signin", r.Handler.SignIn)
	r.Group.POST("/signup", r.Handler.SignUp)
	r.Group.GET("/unique", r.Handler.CheckUniqueEmail)
	return nil
}
