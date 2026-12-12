package recommendation

import (
	"context"
	"fmt"

	"github.com/anthes1s/suggestr/internal/movies"
	"github.com/anthes1s/suggestr/internal/user"
	"github.com/anthes1s/suggestr/package/qdrant"
)

type Service struct {
	Repository    *Repository
	Qdrant        *qdrant.Qdrant
	MoviesService *movies.Service
	UserService   *user.Service
}

func (s *Service) GetRecommendation(ctx context.Context, userID string) (*Recommendation, error) {
	saved, err := s.UserService.GetMovies(ctx, userID)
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
