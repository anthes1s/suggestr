package movies

import (
	"context"
	_ "embed"
	"encoding/json"

	"github.com/anthes1s/suggestr/internal/database"
	"github.com/jackc/pgx/v5"
)

type Repository struct {
	Database *database.Database
}

func (r *Repository) GetByID(ctx context.Context, id string) (*Movie, error) {
	row, err := r.Database.Pool.Query(ctx, sqlGetByID, id)
	if err != nil {
		return nil, err
	}

	movie, err := pgx.CollectOneRow(row, pgx.RowToAddrOfStructByName[Movie])
	if err != nil {
		return nil, err
	}

	return movie, nil
}

func (r *Repository) CreateRaw(ctx context.Context, tmdbID string, imdbID string, raw json.RawMessage) error {
	if _, err := r.Database.Pool.Exec(ctx, sqlCreateRaw, tmdbID, imdbID, raw); err != nil {
		return err
	}
	return nil
}
