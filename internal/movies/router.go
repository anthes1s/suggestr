package movies

import (
	"context"
	"fmt"
	"log"
	"strconv"
	"time"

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

func (r *Router) Seed(ctx context.Context) error {
	offset, err := r.calculateOffset(ctx)
	if err != nil {
		return fmt.Errorf("calculate offset: %w", err)
	}

	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()

	for id := offset + 1; ; id++ {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
		}

		idStr := strconv.Itoa(id)

		movie, err := r.Service.TMDB.GetMovie(ctx, idStr)
		if err != nil {
			log.Printf("seeding %s: get movie: %v", idStr, err)
			continue
		}

		if err := r.createRaw(ctx, movie); err != nil {
			log.Printf("seeding %s: create raw: %v", idStr, err)
			continue
		}

		log.Printf("seeded %s", idStr)
	}
}

func (r *Router) calculateOffset(ctx context.Context) (int, error) {
	var offset int
	query := `SELECT COALESCE(MAX(tmdb_id::int), 0) FROM movie_raw`

	if err := r.Repository.Database.Pool.QueryRow(ctx, query).Scan(&offset); err != nil {
		return 0, err
	}

	return offset, nil
}

func (r *Router) createRaw(ctx context.Context, movie *tmdb.RawPayload) error {
	if _, err := r.Repository.Database.Pool.Exec(ctx, sqlCreateRaw, strconv.Itoa(movie.TMDBID), movie.IMDBID, movie.Raw); err != nil {
		return err
	}

	return nil
}
