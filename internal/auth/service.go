package auth

import (
	"context"
	"fmt"

	"github.com/anthes1s/suggestr/package/cache"
	"github.com/anthes1s/suggestr/package/hasher"
)

type service struct {
	repository *repository
	hasher     *hasher.Hasher
	cache      *cache.Cache
}

func (s *service) SignUp(ctx context.Context, args *SignUpRequest) (*SignUpResponse, error) {
	hash, err := s.hasher.Generate(args.Password)
	if err != nil {
		return nil, err
	}

	user, err := s.repository.CreateAndReturn(ctx, args.Name, args.Email, *hash)
	if err != nil {
		return nil, err
	}

	return &SignUpResponse{
		Name:  user.Name,
		Email: user.Email,
	}, nil
}

func (s *service) SignIn(ctx context.Context, args *SignInRequest) (*SignInResponse, error) {
	user, err := s.repository.FindUserByEmail(ctx, args.Email)
	if err != nil {
		return nil, err
	}

	valid, err := s.hasher.Verify(user.Hash, args.Password)
	if err != nil {
		return nil, err
	}

	if !valid {
		return nil, fmt.Errorf("invalid credentials")
	}

	sid, err := s.cache.CreateSession(ctx, &cache.SessionMetadata{
		UserID: user.ID,
	})
	if err != nil {
		return nil, err
	}

	return &SignInResponse{
		SID: *sid,
	}, nil
}
