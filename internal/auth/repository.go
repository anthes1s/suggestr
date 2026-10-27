package auth

import (
	"context"
	_ "embed"
	"errors"
	"fmt"

	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5"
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
		if pgerr, ok := errors.AsType[*pgconn.PgError](err); ok {
			switch pgerr.Code {
			case pgerrcode.UniqueViolation:
				return nil, fmt.Errorf("user with such email already exist")
			default:
				return nil, err
			}
		}
		return nil, err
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
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("invalid credentials")
		}

		return nil, err
	}

	return &user, nil
}
