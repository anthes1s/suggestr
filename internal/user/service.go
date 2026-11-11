package user

import (
	"context"
	"fmt"
	"io"

	"github.com/anthes1s/suggestr/internal/movies"
	"github.com/anthes1s/suggestr/package/qdrant"
	"github.com/anthes1s/suggestr/package/s3"
)

type Service struct {
	Repository    *Repository
	S3            *s3.S3
	Qdrant        *qdrant.Qdrant
	MoviesService *movies.Service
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

func (s *Service) GetRecommendation(ctx context.Context, userID string) (*Recommendation, error) {
	saved, err := s.Repository.GetUserMovies(ctx, userID)
	if err != nil {
		return nil, err
	}

	if len(saved) < 1 {
		return nil, fmt.Errorf("not enough movies tracked")
	}

	pending, err := s.getPendingRecommendation(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get pending recommendations: %v", err)
	}

	if pending != nil {
		return pending, nil
	}

	recs, err := s.Repository.GetRecommendations(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get all recommendations: %v", err)
	}

	liked := make([]string, 0, len(saved))
	for _, v := range saved {
		if v.UserRating != nil && *v.UserRating > 5 {
			liked = append(liked, v.MovieID)
		}
	}

	disliked := make([]string, 0, len(saved))
	for _, v := range saved {
		if v.UserRating != nil && *v.UserRating < 5 {
			disliked = append(disliked, v.MovieID)
		}
	}

	recommended := make([]string, 0, len(recs))
	for _, v := range recs {
		recommended = append(recommended, v.MovieID)
	}

	p, err := s.Qdrant.RecommendMovie(ctx, liked, disliked, recommended)
	if err != nil {
		return nil, fmt.Errorf("failed to recommend a movie via qdrant: %v", err)
	}

	movie, err := s.MoviesService.Repository.GetByID(ctx, p.Id.GetUuid())
	if err != nil {
		return nil, fmt.Errorf("failed to get a movie by ID: %v", err)
	}

	r, err := s.Repository.CreateRecommendation(ctx, userID, movie.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to create a recommendation: %v", err)
	}

	return r, nil
}

func (s *Service) UpdateRecommendationStatus(ctx context.Context, recommendationID string, status RecommendationStatus) (*Recommendation, error) {
	rec, err := s.Repository.UpdateRecommendationStatus(ctx, recommendationID, status)
	if err != nil {
		return nil, err
	}

	return rec, nil
}

func (s *Service) getPendingRecommendation(ctx context.Context, userID string) (*Recommendation, error) {
	rec, err := s.Repository.GetOldestPendingRecommendation(ctx, userID)
	if err != nil {
		return nil, err
	}

	return rec, nil
}
