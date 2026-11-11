package movies

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"sort"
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

// NOTE: Following code is deprecated and should not be used. Saved for further possible use.
type idExportLine struct {
	ID         int     `json:"id"`
	Popularity float64 `json:"popularity"`
	Adult      bool    `json:"adult"`
}

func (r *Router) FileSeed(ctx context.Context, path string) error {
	ids, err := loadIDs(path)
	if err != nil {
		return fmt.Errorf("load ids: %w", err)
	}

	log.Printf("loaded %d ids from %s", len(ids), path)

	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	var seeded, failed int

	for i, id := range ids {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
		}

		idStr := strconv.Itoa(id)

		movie, err := r.Service.TMDB.GetMovie(ctx, idStr)
		if err != nil {
			log.Printf("seeding %s (%d/%d): get movie: %v", idStr, i+1, len(ids), err)
			failed++
			continue
		}

		if err := r.createRaw(ctx, movie); err != nil {
			log.Printf("seeding %s (%d/%d): create raw: %v", idStr, i+1, len(ids), err)
			failed++
			continue
		}

		seeded++
		log.Printf("seeded %s (%d/%d)", idStr, i+1, len(ids))
	}

	log.Printf("done: seeded %d, failed %d", seeded, failed)

	return nil
}

func (r *Router) PopSeed(ctx context.Context) error {
	currentPage := 1
	maxPage := 1

	for currentPage <= maxPage {
		res, err := r.Service.TMDB.GetPopularMoviesIDs(ctx, currentPage)
		if err != nil {
			return err
		}

		log.Printf("current page: %v, max pages: %v", currentPage, maxPage)

		for _, id := range res.IDs {
			mov, err := r.Service.TMDB.GetMovie(ctx, id)
			if err != nil {
				return err
			}
			log.Printf("seeding movie, id: %s", id)

			if err := r.createRaw(ctx, mov); err != nil {
				return err
			}
		}

		currentPage = res.CurrentPage + 1
		maxPage = res.MaxPages
	}

	return nil
}

func (r *Router) SeqSeed(ctx context.Context) error {
	offset, err := r.calculateOffset(ctx)
	if err != nil {
		return fmt.Errorf("calculate offset: %w", err)
	}

	ticker := time.NewTicker(100 * time.Millisecond)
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

func loadIDs(path string) ([]int, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open ids file: %w", err)
	}
	defer f.Close()

	var entries []idExportLine

	scanner := bufio.NewScanner(f)

	for lineNum := 1; scanner.Scan(); lineNum++ {
		line := scanner.Bytes()
		if len(line) == 0 {
			continue
		}

		var entry idExportLine
		if err := json.Unmarshal(line, &entry); err != nil {
			return nil, fmt.Errorf("line %d: parse: %w", lineNum, err)
		}

		if entry.Adult {
			continue
		}

		entries = append(entries, entry)
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read ids file: %w", err)
	}

	sort.SliceStable(entries, func(i, j int) bool {
		return entries[i].Popularity > entries[j].Popularity
	})

	ids := make([]int, len(entries))
	for i, e := range entries {
		ids[i] = e.ID
	}

	return ids, nil
}
