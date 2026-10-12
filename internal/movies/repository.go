package movies

import (
	"context"
	_ "embed"
	"encoding/json"

	"github.com/anthes1s/suggestr/internal/database"
	"github.com/anthes1s/suggestr/package/helper"
)

//go:embed sql/create_raw.sql
var sqlCreateRaw string

type Repository struct {
	database *database.Database
}

// TODO: Only used for seeding, should be moved to a separate consumer code that's responsible for raw movie creation extracted from TMDB
func (r *Repository) createRaw(ctx context.Context, tmdbID string, imdbID string, raw json.RawMessage) error {
	if _, err := r.database.Pool.Exec(ctx, sqlCreateRaw, tmdbID, imdbID, raw); err != nil {
		err = helper.HandlePgError(err)
		return err
	}
	return nil
}
