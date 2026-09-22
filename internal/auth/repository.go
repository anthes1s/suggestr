package auth

import "github.com/anthes1s/suggestr/internal/database"

type AuthRepository struct {
	Database *database.Database
}

func newRepository(db *database.Database) (*AuthRepository, error) {
	return &AuthRepository{
		Database: db,
	}, nil
}
