package recommendation

import (
	"context"
	"errors"

	"github.com/anthes1s/suggestr/internal/database"
	"github.com/jackc/pgx/v5"
)

type Repository struct {
	Database *database.Database
}

func (r *Repository) CreateRecommendation(ctx context.Context, userID string, movieID string) (*Recommendation, error) {
	var recommendation Recommendation
	if err := r.Database.Pool.QueryRow(
		ctx,
		sqlCreateRecommendation,
		userID,
		movieID,
	).Scan(
		&recommendation.ID,
		&recommendation.UserID,
		&recommendation.MovieID,
		&recommendation.Status,
		&recommendation.CreatedAt,
		&recommendation.UpdatedAt,
	); err != nil {
		return nil, err
	}

	return &recommendation, nil
}

func (r *Repository) GetRecommendations(ctx context.Context, userID string) ([]Recommendation, error) {
	rows, err := r.Database.Pool.Query(ctx, sqlGetRecommendations, userID)
	if err != nil {
		return nil, err
	}

	recs, err := pgx.CollectRows(rows, pgx.RowToStructByName[Recommendation])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}

		return nil, err
	}

	return recs, nil
}

func (r *Repository) UpdateRecommendationStatus(ctx context.Context, recommendationID string, status RecommendationStatus) (*Recommendation, error) {
	var rec Recommendation
	if err := r.Database.Pool.QueryRow(
		ctx,
		sqlUpdateRecommendationStatus,
		recommendationID,
		status,
	).Scan(
		&rec.ID,
		&rec.UserID,
		&rec.MovieID,
		&rec.Status,
		&rec.CreatedAt,
		&rec.UpdatedAt,
	); err != nil {
		return nil, err
	}

	return &rec, nil
}

func (r *Repository) GetOldestPendingRecommendation(ctx context.Context, userID string) (*Recommendation, error) {
	row, err := r.Database.Pool.Query(ctx, sqlGetOldestPendingRecommendation, userID)
	if err != nil {
		return nil, err
	}

	rec, err := pgx.CollectOneRow(row, pgx.RowToStructByName[Recommendation])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}

	return &rec, nil
}
