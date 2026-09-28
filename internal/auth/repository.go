package auth

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/anthes1s/suggestr/internal/database"
)

//go:embed sql/create_user.sql
var sqlCreateAndReturnUser string

//go:embed sql/find_user_by_email.sql
var sqlFindUser string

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

func (r *Repository) CreateAndReturn(ctx context.Context, name string, email string, hash string) (*User, error) {
	var user User
	if err := r.Database.Pool.QueryRow(
		ctx,
		sqlCreateAndReturnUser,
		name, email, hash,
	).Scan(
		&user.CreatedAt, &user.UpdatedAt, &user.ID, &user.Name, &user.Email,
	); err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr); pgErr.Code == "23505" {
			return nil, fmt.Errorf("user already exists")
		}

		return nil, fmt.Errorf("error occurred when trying to write a user to the database: %w", err)
	}

	return &user, nil
}

func (r *Repository) FindUserByEmail(ctx context.Context, email string) (*User, error) {
	var user User
	if err := r.Database.Pool.QueryRow(
		ctx,
		sqlFindUser,
		email,
	).Scan(
		&user.ID, &user.Name, &user.Email, &user.Hash, &user.CreatedAt, &user.UpdatedAt,
	); err != nil {
		return nil, fmt.Errorf("error occurred when trying to read a user from a database: %w", err)
	}

	return &user, nil
}
