package user

import (
	"context"

	"github.com/anthes1s/suggestr/internal/movies"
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

func (s *Service) RemoveMovie(ctx context.Context, userID, movieID string) (*SavedMovie, error) {
	removed, err := s.repository.DeleteUserMovie(ctx, userID, movieID)
	if err != nil {
		return nil, err
	}

	return removed, nil
}

func (s *Service) UpdateMovieStatus(ctx context.Context, userID string, movieID string, status movies.WatchStatus) (*SavedMovie, error) {
	updated, err := s.repository.UpdateUserMovieStatus(ctx, userID, movieID, status)
	if err != nil {
		return nil, err
	}

	return updated, nil
}

func (s *Service) MarkAsWatched() {
}
