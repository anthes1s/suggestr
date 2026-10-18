package user

import (
	"context"
	_ "embed"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/anthes1s/suggestr/internal/database"
	"github.com/anthes1s/suggestr/internal/movies"
	"github.com/anthes1s/suggestr/package/helper"
)

type Repository struct {
	Database *database.Database
}

func (r *Repository) GetUserMovies(ctx context.Context, userID string) ([]SavedMovie, error) {
	rows, err := r.Database.Pool.Query(ctx, sqlGetUserMovies, userID)
	if err != nil {
		err = helper.HandlePgError(err)
		return nil, err
	}

	movies, err := pgx.CollectRows(rows, pgx.RowToStructByName[SavedMovie])
	if err != nil {
		err = helper.HandlePgError(err)
		return nil, err
	}

	return movies, nil
}

func (r *Repository) AddMovie(ctx context.Context, userID string, movieID string) error {
	if _, err := r.Database.Pool.Exec(ctx, sqlAddMovie, userID, movieID); err != nil {
		err = helper.HandlePgError(err)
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
		err = helper.HandlePgError(err)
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
		err = helper.HandlePgError(err)
		return nil, err
	}

	return &updated, nil
}
