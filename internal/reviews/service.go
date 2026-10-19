package reviews

import (
	"context"
)

type Service struct {
	Repository *Repository
}

func (s *Service) CreateReview(ctx context.Context, userID string, movieID string, text string, rating int) (*Review, error) {
	review, err := s.Repository.Create(ctx, userID, movieID, text, rating)
	if err != nil {
		return nil, err
	}

	return review, nil
}
