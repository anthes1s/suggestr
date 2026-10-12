package movies

import (
	"context"
	"log"
	"strconv"

	"github.com/anthes1s/suggestr/package/tmdb"
)

type Service struct {
	repository *Repository
	tmdb       *tmdb.TMDB
}

// TODO: Remove as soon as proper producer is written
func (s *Service) Seed(ctx context.Context) {
	offset := 1
	max := 100

	go func() {
		for offset < max {
			if ctx.Err() != nil {
				return
			}

			m, err := s.tmdb.GetMovie(ctx, strconv.Itoa(offset))
			if err != nil {
				log.Printf("error occurred during movie seeding: %v", err)
				offset++
				continue
			}

			if err := s.repository.CreateWithRaw(ctx, strconv.Itoa(m.TMDBID), m.IMDBID, m.Raw); err != nil {
				log.Printf("error occurred during movie seeding: %v", err)
				offset++
				continue
			}
		}
	}()
}
