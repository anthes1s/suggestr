package reviews

import (
	"context"

	"github.com/anthes1s/suggestr/internal/database"
	"github.com/anthes1s/suggestr/package/helper"
)

type Repository struct {
	Database *database.Database
}

func (r *Repository) Create(ctx context.Context, userID string, movieID string, text string, rating int) (*Review, error) {
	review, err := r.query(ctx, sqlCreateReview, userID, movieID, text, rating)
	if err != nil {
		return nil, err
	}

	return review, nil
}

func (r *Repository) Remove(ctx context.Context, userID string, movieID string) (*Review, error) {
	review, err := r.query(ctx, sqlRemoveReview, userID, movieID)
	if err != nil {
		return nil, err
	}

	return review, nil
}

func (r *Repository) Edit(ctx context.Context, userID string, movieID string, text string, rating int) (*Review, error) {
	review, err := r.query(ctx, sqlEditReview, userID, movieID, text, rating)
	if err != nil {
		return nil, err
	}

	return review, nil
}

func (r *Repository) query(ctx context.Context, query string, args ...any) (*Review, error) {
	var review Review

	if err := r.Database.Pool.QueryRow(
		ctx,
		query,
		args...,
	).Scan(
		&review.ID,
		&review.UserID,
		&review.MovieID,
		&review.Text,
		&review.Rating,
		&review.CreatedAt,
		&review.UpdatedAt,
	); err != nil {
		err = helper.HandlePgError(err)
		return nil, err
	}

	return &review, nil
}
