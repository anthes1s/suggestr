package user

import (
	"github.com/gin-gonic/gin"

	"github.com/anthes1s/suggestr/internal/database"
	"github.com/anthes1s/suggestr/package/cache"
	"github.com/anthes1s/suggestr/package/middleware"
)

type Router struct {
	group      *gin.RouterGroup
	handler    *Handler
	Service    *Service
	repository *Repository
	middleware []gin.HandlerFunc
}

func New(rg *gin.RouterGroup, db *database.Database, cache *cache.Cache) (*Router, error) {
	user := rg.Group("/user")

	repository := new(Repository{
		database: db,
	})

	service := new(Service{
		repository: repository,
	})

	handler := new(Handler{
		Service: service,
		cache:   cache,
	})

	return &Router{
		group:      user,
		repository: repository,
		handler:    handler,
		Service:    service,
		middleware: []gin.HandlerFunc{
			middleware.Authorization(cache),
		},
	}, nil
}

func (r *Router) Register() error {
	r.group.Use(r.middleware...)

	r.group.GET("/movies", r.handler.GetMovies)
	r.group.POST("/movie", r.handler.AddMovie)
	r.group.PATCH("/movie/status", r.handler.UpdateStatus)
	r.group.DELETE("/movie", r.handler.RemoveMovie)

	return nil
}
