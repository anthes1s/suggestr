package movies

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
	movies := rg.Group("/movies")

	repository := new(Repository{
		Database: db,
	})

	service := new(Service{
		Repository: repository,
	})

	handler := new(Handler{
		Service: service,
	})

	return &Router{
		Group:      movies,
		Repository: repository,
		Handler:    handler,
		Service:    service,
	}, nil
}
