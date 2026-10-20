package movies

import (
	"context"
	"log"

	"github.com/gin-gonic/gin"

	"github.com/anthes1s/suggestr/internal/database"
	"github.com/anthes1s/suggestr/package/tmdb"
)

type Router struct {
	group      *gin.RouterGroup
	handler    *Handler
	Service    *Service
	repository *Repository
}

func New(rg *gin.RouterGroup, db *database.Database, tmdb *tmdb.TMDB) (*Router, error) {
	movies := rg.Group("/movies")

	repository := new(Repository{
		database: db,
	})

	service := new(Service{
		repository: repository,
		tmdb:       tmdb,
	})

	handler := new(Handler{
		Service: service,
	})

	return &Router{
		group:      movies,
		repository: repository,
		handler:    handler,
		Service:    service,
	}, nil
}

func (r *Router) Register() error {
	return nil
}

// TODO: Remove as soon as proper producer is written
func (r *Router) Seed(ctx context.Context) {
	errChannel := r.Service.seed(ctx)

	go func() {
		for err := range errChannel {
			log.Printf("error occurred during seeding: %v", err)
		}
	}()
}
