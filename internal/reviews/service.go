package reviews

import (
	"context"
)

type Service struct {
	Repository *Repository
}

func (s *Service) GetReviews(ctx context.Context, movieID string) ([]Review, error) {
	reviews, err := s.Repository.GetAllByMovieID(ctx, movieID)
	if err != nil {
		return nil, err
	}

	return reviews, nil
}

func (s *Service) CreateReview(ctx context.Context, userID string, movieID string, text string, rating int) (*Review, error) {
	review, err := s.Repository.Create(ctx, userID, movieID, text, rating)
	if err != nil {
		return nil, err
	}

	return review, nil
}

func (s *Service) RemoveReview(ctx context.Context, userID string, movieID string) (*Review, error) {
	review, err := s.Repository.Remove(ctx, userID, movieID)
	if err != nil {
		return nil, err
	}

	return review, nil
}

func (s *Service) EditReview(ctx context.Context, userID string, movieID string, text string, rating int) (*Review, error) {
	review, err := s.Repository.Edit(ctx, userID, movieID, text, rating)
	if err != nil {
		return nil, err
	}

	return review, nil
}
