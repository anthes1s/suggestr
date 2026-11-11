package user

import (
	"context"
	_ "embed"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/anthes1s/suggestr/internal/database"
	"github.com/anthes1s/suggestr/internal/movies"
)

type Repository struct {
	Database *database.Database
}

func (r *Repository) EditProfile(ctx context.Context, userID string, username string, avatarURL string) (*User, error) {
	var updated User
	if err := r.Database.Pool.QueryRow(
		ctx,
		sqlEditProfile,
		userID,
		username,
		avatarURL,
	).Scan(
		&updated.ID,
		&updated.Name,
		&updated.Email,
		&updated.Avatar,
		&updated.CreatedAt,
	); err != nil {
		return nil, err
	}

	return &updated, nil
}

func (r *Repository) GetUserProfile(ctx context.Context, userID string) (*User, error) {
	var user User
	if err := r.Database.Pool.QueryRow(
		ctx,
		sqlGetUserProfile,
		userID,
	).Scan(
		&user.ID,
		&user.Name,
		&user.Avatar,
		&user.Email,
		&user.CreatedAt,
	); err != nil {
		return nil, err
	}

	return &user, nil
}

func (r *Repository) GetUserMovies(ctx context.Context, userID string) ([]SavedMovie, error) {
	rows, err := r.Database.Pool.Query(ctx, sqlGetUserMovies, userID)
	if err != nil {
		return nil, err
	}

	movies, err := pgx.CollectRows(rows, pgx.RowToStructByName[SavedMovie])
	if err != nil {
		return nil, err
	}

	return movies, nil
}

func (r *Repository) AddMovie(ctx context.Context, userID string, movieID string) error {
	if _, err := r.Database.Pool.Exec(ctx, sqlAddMovie, userID, movieID); err != nil {
		return err
	}

	return nil
}

func (r *Repository) DeleteUserMovie(ctx context.Context, userID string, movieID string) (*SavedMovie, error) {
	var removed SavedMovie
	if err := r.Database.Pool.QueryRow(
		ctx,
		sqlRemoveUserMovie,
		userID,
		movieID,
	).Scan(
		&removed.ID,
		&removed.MovieID,
		&removed.Name,
		&removed.Status,
		&removed.CreatedAt,
	); err != nil {
		return nil, err
	}

	return &removed, nil
}

func (r *Repository) UpdateUserMovieStatus(ctx context.Context, userID string, movieID string, status movies.WatchStatus) (*SavedMovie, error) {
	var watchedAt time.Time
	if status == movies.WatchStatusFinished {
		watchedAt = time.Now()
	}

	var updated SavedMovie
	if err := r.Database.Pool.QueryRow(
		ctx,
		sqlUpdateUserMovieStatus,
		userID,
		movieID,
		status,
		watchedAt,
	).Scan(
		&updated.ID,
		&updated.MovieID,
		&updated.Name,
		&updated.Status,
		&updated.WatchedAt,
		&updated.CreatedAt,
	); err != nil {
		return nil, err
	}

	return &updated, nil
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
