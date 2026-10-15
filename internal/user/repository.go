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

var (
	//go:embed sql/add_user_movie.sql
	sqlAddMovie string
	//go:embed sql/get_user_movies.sql
	sqlGetUserMovies string
	//go:embed sql/remove_user_movie.sql
	sqlRemoveUserMovie string
	//go:embed sql/update_user_movie_status.sql
	sqlUpdateUserMovieStatus string
)

type Repository struct {
	database *database.Database
}

type SavedMovie struct {
	ID        string             `json:"id" db:"id"`
	MovieID   string             `json:"movie_id" db:"movie_id"`
	Name      string             `json:"name" db:"name"`
	Status    movies.WatchStatus `json:"status" db:"status"`
	CreatedAt time.Time          `json:"created_at" db:"created_at"`
}

func (r *Repository) GetUserMovies(ctx context.Context, userID string) ([]SavedMovie, error) {
	rows, err := r.database.Pool.Query(ctx, sqlGetUserMovies, userID)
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
	if _, err := r.database.Pool.Exec(ctx, sqlAddMovie, userID, movieID); err != nil {
		err = helper.HandlePgError(err)
		return err
	}

	return nil
}

func (r *Repository) DeleteUserMovie(ctx context.Context, userID string, movieID string) (*SavedMovie, error) {
	var removed SavedMovie
	if err := r.database.Pool.QueryRow(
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
	var updated SavedMovie
	if err := r.database.Pool.QueryRow(
		ctx,
		sqlUpdateUserMovieStatus,
		userID,
		movieID,
		status,
	).Scan(
		&updated.ID,
		&updated.MovieID,
		&updated.Name,
		&updated.Status,
		&updated.CreatedAt,
	); err != nil {
		err = helper.HandlePgError(err)
		return nil, err
	}

	return &updated, nil
}
