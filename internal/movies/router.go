package movies

import (
	"github.com/gin-gonic/gin"

	"github.com/anthes1s/suggestr/internal/database"
	"github.com/anthes1s/suggestr/package/cache"
	"github.com/anthes1s/suggestr/package/middleware"
	"github.com/anthes1s/suggestr/package/tmdb"
)

type Router struct {
	Group      *gin.RouterGroup
	Handler    *Handler
	Service    *Service
	Repository *Repository
	Middleware gin.HandlersChain
}

func New(rg *gin.RouterGroup, db *database.Database, tmdb *tmdb.TMDB, cache *cache.Cache) (*Router, error) {
	movies := rg.Group("/movie")

	repository := new(Repository{
		Database: db,
	})

	service := new(Service{
		Repository: repository,
		TMDB:       tmdb,
	})

	handler := new(Handler{
		Service: service,
	})

	return &Router{
		Group:      movies,
		Repository: repository,
		Handler:    handler,
		Service:    service,
		Middleware: gin.HandlersChain{middleware.Authorization(cache)},
	}, nil
}

func (r *Router) Register() error {
	r.Group.Use(r.Middleware...)

	r.Group.GET("/", r.Handler.Get)

	return nil
}
