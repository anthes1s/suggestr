package auth

import (
	"context"
	_ "embed"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/anthes1s/suggestr/internal/database"
)

type Repository struct {
	Database *database.Database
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
