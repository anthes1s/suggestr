package user

import (
	"context"
	_ "embed"

	"github.com/anthes1s/suggestr/internal/database"
	"github.com/anthes1s/suggestr/package/helper"
)

//go:embed sql/add_movie.sql
var sqlAddMovie string

type Repository struct {
	database *database.Database
}

func (r *Repository) Get() {
}

func (r *Repository) Create(ctx context.Context, userID string, movieID string) error {
	if _, err := r.database.Pool.Exec(ctx, sqlAddMovie, userID, movieID); err != nil {
		err = helper.HandlePgError(err)
		return err
	}

	return nil
}

func (r *Repository) Delete() {
}

func (r *Repository) Update() {
}
