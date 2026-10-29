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
		sqlGetById,
		id).Scan(
		&movie.ID,
		&movie.TMDBID,
		&movie.IMDBID,
		&movie.Name,
		&movie.Overview,
		&movie.IMDBRating,
		&movie.SuggestrRating,
		&movie.UpdatedAt,
		&movie.CreatedAt,
	); err != nil {
		return nil, err
	}

	return &movie, nil
}

func (r *Repository) createRaw(ctx context.Context, tmdbID string, imdbID string, raw json.RawMessage) error {
	if _, err := r.Database.Pool.Exec(ctx, sqlCreateRaw, tmdbID, imdbID, raw); err != nil {
		return err
	}
	return nil
}
