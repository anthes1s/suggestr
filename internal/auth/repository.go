package auth

import (
	"context"
	_ "embed"
	"fmt"
	"time"

	"github.com/anthes1s/suggestr/internal/database"
)

//go:embed sql/create_user.sql
var sqlCreateAndReturnUser string

type Repository struct {
	Database *database.Database
}

type User struct {
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
	ID        string    `json:"id" db:"id"`
	Name      string    `json:"name" db:"name"`
	Email     string    `json:"email" db:"email"`
	Hash      string    `json:"hash" db:"hash"`
}

func newRepository(db *database.Database) (*Repository, error) {
	return &Repository{
		Database: db,
	}, nil
}

func (ar *Repository) CreateAndReturn(ctx context.Context, name string, email string, hash string) (*User, error) {
	var user User
	if err := ar.Database.Pool.QueryRow(
		ctx,
		sqlCreateAndReturnUser,
		name, email, hash,
	).Scan(&user.CreatedAt, &user.UpdatedAt, &user.ID, &user.Name, &user.Email); err != nil {
		return nil, fmt.Errorf("error occurred when trying to write a user to the database: %w", err)
	}

	return &user, nil
}
