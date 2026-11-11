package movies

import (
	"context"
	_ "embed"
	"encoding/json"

	"github.com/anthes1s/suggestr/internal/database"
)

type Repository struct {
	Database *database.Database
}

func (r *Repository) GetByID(ctx context.Context, id string) (*Movie, error) {
	var movie Movie
	if err := r.Database.Pool.QueryRow(
		ctx,
		sqlGetByID,
		id).Scan(
		&movie.ID,
		&movie.TMDBID,
		&movie.IMDBID,
		&movie.Name,
		&movie.Overview,
		&movie.Poster,
		&movie.IMDBRating,
		&movie.SuggestrRating,
		&movie.UpdatedAt,
		&movie.CreatedAt,
	); err != nil {
		return nil, err
	}

	return &movie, nil
}

func (r *Repository) GetByIDWithGenres(ctx context.Context, id string) (*MovieWithGenres, error) {
	var m MovieWithGenres
	if err := r.Database.Pool.QueryRow(
		ctx,
		sqlGetByIDWithGenres,
		id,
	).Scan(
		&m.ID,
		&m.TMDBID,
		&m.IMDBID,
		&m.Name,
		&m.Overview,
		&m.Poster,
		&m.IMDBRating,
		&m.SuggestrRating,
		&m.Genres,
		&m.UpdatedAt,
		&m.CreatedAt,
	); err != nil {
		return nil, err
	}

	return &m, nil
}

func (r *Repository) CreateRaw(ctx context.Context, tmdbID string, imdbID string, raw json.RawMessage) error {
	if _, err := r.Database.Pool.Exec(ctx, sqlCreateRaw, tmdbID, imdbID, raw); err != nil {
		return err
	}
	return nil
}
