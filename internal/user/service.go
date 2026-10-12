package user

import (
	"context"
)

type Service struct {
	repository *Repository
}

func (s *Service) Add(ctx context.Context, userID string, movieID string) error {
	if err := s.repository.Create(ctx, userID, movieID); err != nil {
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
