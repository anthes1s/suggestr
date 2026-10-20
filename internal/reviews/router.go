package reviews

import (
	"github.com/gin-gonic/gin"

	"github.com/anthes1s/suggestr/internal/database"
)

type Router struct {
	Group      *gin.RouterGroup
	Handler    *Handler
	Service    *Service
	Repository *Repository
}

func New(rg *gin.RouterGroup, db *database.Database) (*Router, error) {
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
	}, nil
}

func (r *Router) Register() error {
	r.Group.POST("/", r.Handler.Create)
	r.Group.PATCH("/", r.Handler.Edit)
	r.Group.DELETE("/", r.Handler.Remove)
	return nil
}
