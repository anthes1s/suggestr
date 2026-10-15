package movies

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"time"

	"github.com/anthes1s/suggestr/internal/database"
	"github.com/anthes1s/suggestr/package/helper"
)

//go:embed sql/create_raw.sql
var sqlCreateRaw string

type Repository struct {
	database *database.Database
}

type WatchStatus string

func (ws WatchStatus) IsValid() bool {
	switch ws {
	case WatchStatusPlanned, WatchStatusWatching, WatchStatusFinished:
		{
			return true
		}
	}
	return false
}

func (ws *WatchStatus) UnmarshalJSON(b []byte) error {
	var s string
	if err := json.Unmarshal(b, &s); err != nil {
		return err
	}

	status := WatchStatus(s)
	if !status.IsValid() {
		return fmt.Errorf("invalid watch status")
	}

	*ws = status

	return nil
}

const (
	WatchStatusPlanned  WatchStatus = "planned"
	WatchStatusWatching WatchStatus = "watching"
	WatchStatusFinished WatchStatus = "finished"
)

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

// TODO: Only used for seeding, should be moved to a separate consumer code that's responsible for raw movie creation extracted from TMDB
func (r *Repository) createRaw(ctx context.Context, tmdbID string, imdbID string, raw json.RawMessage) error {
	if _, err := r.database.Pool.Exec(ctx, sqlCreateRaw, tmdbID, imdbID, raw); err != nil {
		err = helper.HandlePgError(err)
		return err
	}
	return nil
}
