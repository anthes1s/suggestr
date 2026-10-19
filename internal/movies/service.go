package movies

import (
	"context"
	"strconv"

	"github.com/anthes1s/suggestr/package/tmdb"
)

type Service struct {
	repository *Repository
	tmdb       *tmdb.TMDB
}

// TODO: Remove as soon as proper producer is written
func (s *Service) seed(ctx context.Context) chan error {
	offset := 1
	max := 100
	channel := make(chan error, 2)
	maxAttempts := 1
	currentAttempt := 0

	go func() {
		defer close(channel)

		for offset < max {

			if ctx.Err() != nil {
				return
			}

			if currentAttempt >= maxAttempts {
				offset++
				currentAttempt = 0
				continue
			}

			m, err := s.tmdb.GetMovie(ctx, strconv.Itoa(offset))
			if err != nil {
				channel <- err
				currentAttempt++
				continue
			}

			if err := s.repository.createRaw(ctx, strconv.Itoa(m.TMDBID), m.IMDBID, m.Raw); err != nil {
				channel <- err
				currentAttempt++
				continue
			}

			offset++
		}
	}()

	return channel
}
