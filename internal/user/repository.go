package user

import (
	"context"
	_ "embed"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/anthes1s/suggestr/internal/database"
	"github.com/anthes1s/suggestr/package/helper"
)

//go:embed sql/add_user_movie.sql
var sqlAddMovie string

//go:embed sql/get_user_movies.sql
var sqlGetUserMovies string

//go:embed sql/remove_user_movie.sql
var sqlRemoveUserMovie string

type Repository struct {
	database *database.Database
}

type Movie struct {
	ID        string    `json:"id" db:"id"`
	TMDBID    string    `json:"tmdb_id" db:"tmdb_id"`
	IMDBID    string    `json:"imdb_id" db:"imdb_id"`
	Name      string    `json:"name" db:"name"`
	Overview  string    `json:"overview" db:"overview"`
	Rating    float32   `json:"rating" db:"rating"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

type SavedMovie struct {
	ID        string    `json:"id" db:"id"`
	MovieID   string    `json:"movie_id" db:"movie_id"`
	Name      string    `json:"name" db:"name"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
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

func (r *Repository) DeleteUserMovie(ctx context.Context, userID string, movieID string) (string, error) {
	var removedMovieID string
	if err := r.database.Pool.QueryRow(
		ctx,
		sqlRemoveUserMovie,
		userID,
		movieID,
	).Scan(&removedMovieID); err != nil {
		err = helper.HandlePgError(err)
		return "", err
	}

	return removedMovieID, nil
}

func (r *Repository) Update() {
}
