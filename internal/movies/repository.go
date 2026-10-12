package movies

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"log"

	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/anthes1s/suggestr/internal/database"
)

//go:embed sql/create_movie.sql
var sqlCreateMovie string

type Repository struct {
	database *database.Database
}

func (r *Repository) CreateWithRaw(ctx context.Context, tmdbID string, imdbID string, raw json.RawMessage) error {
	if _, err := r.database.Pool.Exec(ctx, sqlCreateMovie, tmdbID, imdbID, raw); err != nil {
		if pgErr, bool := errors.AsType[*pgconn.PgError](err); bool {
			switch pgErr.Code {
			case pgerrcode.UniqueViolation:
				{
					log.Println("resource already exists, skipping")
					return nil
				}
			default:
				{
					return pgErr
				}
			}
		}
		return err
	}
	return nil
}
