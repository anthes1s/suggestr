package auth

import (
	"context"
	"fmt"

	"github.com/anthes1s/suggestr/package/cache"
	"github.com/anthes1s/suggestr/package/hasher"
)

type Service struct {
	Repository *Repository
	Hasher     *hasher.Hasher
	Cache      *cache.Cache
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

	sid, err := s.Cache.CreateSession(ctx, &cache.SessionMetadata{
		UserID: user.ID,
	})
	if err != nil {
		return nil, err
	}

	return &SignUpResponse{
		SID: *sid,
	}, nil
}

func (s *Service) SignIn(ctx context.Context, args *SignInRequest) (*SignInResponse, error) {
	user, err := s.Repository.FindUserByEmail(ctx, args.Email)
	if err != nil {
		return nil, err
	}

	valid, err := s.Hasher.Verify(user.Hash, args.Password)
	if err != nil {
		return nil, fmt.Errorf("invalid credentials")
	}

	if !valid {
		return nil, fmt.Errorf("invalid credentials")
	}

	sid, err := s.Cache.CreateSession(ctx, &cache.SessionMetadata{
		UserID: user.ID,
	})
	if err != nil {
		return nil, fmt.Errorf("unexpected error")
	}

	return &SignInResponse{
		SID: *sid,
	}, nil
}

func (s *Service) CheckUniqueEmail(ctx context.Context, email string) (bool, error) {
	user, err := s.Repository.FindUserByEmail(ctx, email)
	if user == nil {
		return true, nil
	}

	if err != nil {
		return true, err
	}

	return false, nil
}
