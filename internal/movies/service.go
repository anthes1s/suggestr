package movies

import (
	"context"

	"github.com/anthes1s/suggestr/package/tmdb"
)

type Service struct {
	Repository *Repository
	TMDB       *tmdb.TMDB
}

func (s *Service) Get(ctx context.Context, id string) (*Movie, error) {
	movie, err := s.Repository.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	return movie, nil
}

func FlatGenres(input []Genre) []string {
	output := make([]string, len(input))
	for i, v := range input {
		output[i] = v.Name
	}

	return output
}

func FlatKeywords(input []Keyword) []string {
	output := make([]string, len(input))
	for i, v := range input {
		output[i] = v.Text
	}

	return output
}
