package movies

import (
	"context"
	_ "embed"
	"encoding/json"

	"github.com/anthes1s/suggestr/internal/database"
)

type Repository struct {
	database *database.Database
}

func (r *Repository) createRaw(ctx context.Context, tmdbID string, imdbID string, raw json.RawMessage) error {
	if _, err := r.database.Pool.Exec(ctx, sqlCreateRaw, tmdbID, imdbID, raw); err != nil {
		return err
	}
	return nil
}
