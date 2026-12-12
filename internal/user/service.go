package user

import (
	"context"
	"io"

	"github.com/anthes1s/suggestr/internal/movies"
	"github.com/anthes1s/suggestr/package/s3"
)

type Service struct {
	Repository *Repository
	S3         *s3.S3
}

func (s *Service) EditProfile(ctx context.Context, userID string, username string, avatar io.Reader) (*User, error) {
	url, err := s.S3.UploadAvatar(ctx, avatar)
	if err != nil {
		return nil, err
	}

	user, err := s.Repository.EditProfile(ctx, userID, username, url)
	if err != nil {
		return nil, err
	}

	return user, nil
}

func (s *Service) GetUserProfile(ctx context.Context, userID string) (*User, error) {
	user, err := s.Repository.GetUserProfile(ctx, userID)
	if err != nil {
		return nil, err
	}

	return user, nil
}

func (s *Service) GetMovies(ctx context.Context, userID string) ([]SavedMovie, error) {
	movies, err := s.Repository.GetUserMovies(ctx, userID)
	if err != nil {
		return nil, err
	}

	return movies, nil
}

func (s *Service) AddMovie(ctx context.Context, userID string, movieID string) error {
	if err := s.Repository.AddMovie(ctx, userID, movieID); err != nil {
		return err
	}

	return nil
}

func (s *Service) RemoveMovie(ctx context.Context, userID, movieID string) (*SavedMovie, error) {
	removed, err := s.Repository.DeleteUserMovie(ctx, userID, movieID)
	if err != nil {
		return nil, err
	}

	return removed, nil
}

func (s *Service) UpdateMovieStatus(ctx context.Context, userID string, movieID string, status movies.WatchStatus) (*SavedMovie, error) {
	updated, err := s.Repository.UpdateUserMovieStatus(ctx, userID, movieID, status)
	if err != nil {
		return nil, err
	}

	return updated, nil
}
