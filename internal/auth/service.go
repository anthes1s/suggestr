package auth

import (
	"context"
	"fmt"

	"github.com/anthes1s/suggestr/internal/cache"
	"github.com/anthes1s/suggestr/internal/hasher"
)

type Service struct {
	Repository *Repository
	Hasher     *hasher.Hasher
	Cache      *cache.Cache
}

func newService(r *Repository, h *hasher.Hasher, c *cache.Cache) (*Service, error) {
	return &Service{
		Repository: r,
		Hasher:     h,
		Cache:      c,
	}, nil
}

func (s *Service) SignUp(ctx context.Context, args *SignUpRequest) (*SignUpResponse, error) {
	hash, err := s.Hasher.Generate(args.Password)
	if err != nil {
		return nil, err
	}

	user, err := s.Repository.CreateAndReturn(ctx, args.Name, args.Email, *hash)
	if err != nil {
		return nil, err
	}

	return &SignUpResponse{
		Name:  user.Name,
		Email: user.Email,
	}, nil
}

func (s *Service) SignIn(ctx context.Context, args *SignInRequest) (*SignInResponse, error) {
	user, err := s.Repository.FindUserByEmail(ctx, args.Email)
	if err != nil {
		return nil, err
	}

	valid, err := s.Hasher.Verify(user.Hash, args.Password)
	if err != nil {
		return nil, err
	}

	if !valid {
		return nil, fmt.Errorf("invalid credentials")
	}

	sid, err := s.Cache.CreateSession(ctx, &cache.SessionMetadata{
		UserID: user.ID,
	})
	if err != nil {
		return nil, err
	}

	return &SignInResponse{
		SID: *sid,
	}, nil
}
