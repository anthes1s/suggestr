package auth

import (
	"context"
	"fmt"

	"github.com/anthes1s/suggestr/internal/hasher"
)

type Service struct {
	Repository *Repository
	Hasher     *hasher.Hasher
}

func newService(r *Repository, h *hasher.Hasher) (*Service, error) {
	return &Service{
		Repository: r,
		Hasher:     h,
	}, nil
}

func (s *Service) SignUp(ctx context.Context, args *SignUpRequest) (*SignUpResponse, error) {
	hash, err := s.Hasher.Generate(args.Password)
	if err != nil {
		return nil, err
	}

	user, err := s.Repository.CreateAndReturn(ctx, args.Name, args.Email, *hash)
	if err != nil {
		return nil, fmt.Errorf("error occurred while creating a user: %v", err)
	}

	return &SignUpResponse{
		Name:  user.Name,
		Email: user.Email,
	}, nil
}
