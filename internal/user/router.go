package user

import (
	"github.com/gin-gonic/gin"

	"github.com/anthes1s/suggestr/internal/database"
	"github.com/anthes1s/suggestr/internal/movies"
	"github.com/anthes1s/suggestr/package/cache"
	"github.com/anthes1s/suggestr/package/middleware"
	"github.com/anthes1s/suggestr/package/qdrant"
	"github.com/anthes1s/suggestr/package/s3"
)

type Router struct {
	Group      *gin.RouterGroup
	Handler    *Handler
	Service    *Service
	Repository *Repository
	Middleware gin.HandlersChain
}

func New(rg *gin.RouterGroup, db *database.Database, cache *cache.Cache, s *s3.S3, ms *movies.Service, q *qdrant.Qdrant) (*Router, error) {
	user := rg.Group("/user")

	repository := new(Repository{
		Database: db,
	})

	service := new(Service{
		Repository:    repository,
		S3:            s,
		MoviesService: ms,
		Qdrant:        q,
	})

	handler := new(Handler{
		Service: service,
		Cache:   cache,
	})

	return &Router{
		Group:      user,
		Repository: repository,
		Handler:    handler,
		Service:    service,
		Middleware: []gin.HandlerFunc{
			middleware.Authorization(cache),
		},
	}, nil
}

func (r *Router) Register() error {
	r.Group.Use(r.Middleware...)

	r.Group.PATCH("/recommendation/:id", r.Handler.HandleRecommendation)
	r.Group.GET("/recommendation", r.Handler.GetRecommendation)
	r.Group.GET("/profile", r.Handler.GetUserProfile)
	r.Group.PATCH("/profile", r.Handler.EditProfile)
	r.Group.GET("/movies", r.Handler.GetMovies)
	r.Group.POST("/movie", r.Handler.AddMovie)
	r.Group.PATCH("/movie/status", r.Handler.UpdateStatus)
	r.Group.DELETE("/movie", r.Handler.RemoveMovie)

	return nil
}
