package reviews

import (
	"github.com/gin-gonic/gin"

	"github.com/anthes1s/suggestr/internal/database"
	"github.com/anthes1s/suggestr/package/cache"
	"github.com/anthes1s/suggestr/package/middleware"
)

type Router struct {
	Group      *gin.RouterGroup
	Handler    *Handler
	Service    *Service
	Repository *Repository
	Middleware gin.HandlersChain
}

func New(rg *gin.RouterGroup, db *database.Database, cache *cache.Cache) (*Router, error) {
	g := rg.Group("/review")

	r := new(Repository{
		Database: db,
	})

	s := new(Service{
		Repository: r,
	})

	h := new(Handler{
		Service: s,
	})

	return &Router{
		Group:      g,
		Repository: r,
		Handler:    h,
		Service:    s,
		Middleware: gin.HandlersChain{middleware.Authorization(cache)},
	}, nil
}

func (r *Router) Register() error {
	r.Group.Use(r.Middleware...)

	r.Group.GET("/", r.Handler.Get)
	r.Group.POST("/", r.Handler.Create)
	r.Group.PATCH("/", r.Handler.Edit)
	r.Group.DELETE("/", r.Handler.Remove)
	return nil
}
