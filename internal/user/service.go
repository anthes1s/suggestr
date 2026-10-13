package user

import (
	"context"
)

type Service struct {
	repository *Repository
}

func (s *Service) GetMovies(ctx context.Context, userID string) ([]SavedMovie, error) {
	movies, err := s.repository.GetUserMovies(ctx, userID)
	if err != nil {
		return nil, err
	}

	return movies, nil
}

func (s *Service) AddMovie(ctx context.Context, userID string, movieID string) error {
	if err := s.repository.AddMovie(ctx, userID, movieID); err != nil {
		return err
	}

	return nil
}

func (s *Service) Remove() {
}

func (s *Service) UpdateStatus() {
}

func (s *Service) MarkAsWatched() {
}
