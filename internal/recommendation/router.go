package recommendation

import (
	"github.com/anthes1s/suggestr/internal/database"
	"github.com/anthes1s/suggestr/internal/movies"
	"github.com/anthes1s/suggestr/internal/user"
	"github.com/anthes1s/suggestr/package/cache"
	"github.com/anthes1s/suggestr/package/middleware"
	"github.com/anthes1s/suggestr/package/qdrant"
	"github.com/gin-gonic/gin"
)

type Router struct {
	Group      *gin.RouterGroup
	Handler    *Handler
	Service    *Service
	Repository *Repository
	Middleware gin.HandlersChain
}

func New(rg *gin.RouterGroup, db *database.Database, cache *cache.Cache, ms *movies.Service, us *user.Service, q *qdrant.Qdrant) (*Router, error) {
	recommendation := rg.Group("/recommendation")

	repository := new(Repository{
		Database: db,
	})

	service := new(Service{
		Repository:    repository,
		Qdrant:        q,
		MoviesService: ms,
		UserService:   us,
	})

	handler := new(Handler{
		Service: service,
	})

	return &Router{
		Group:      recommendation,
		Repository: repository,
		Handler:    handler,
		Service:    service,
		Middleware: []gin.HandlerFunc{middleware.Authorization(cache)},
	}, nil
}

func (r *Router) Register() error {
	r.Group.Use(r.Middleware...)

	r.Group.PATCH("/:id", r.Handler.HandleRecommendation)
	r.Group.GET("/", r.Handler.GetRecommendation)

	return nil
}
