package helper

import (
	"errors"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5/pgconn"
)

func GetJSON[T any](ctx *gin.Context) (*T, error) {
	var data T
	if err := ctx.ShouldBindJSON(&data); err != nil {
		return nil, err
	}

	return &data, nil
}

func HandlePgError(err error) error {
	if pgErr, bool := errors.AsType[*pgconn.PgError](err); bool {
		switch pgErr.Code {
		case pgerrcode.ForeignKeyViolation:
			{
				log.Printf("fkey violation: %v", err)
				return err
			}
		case pgerrcode.UniqueViolation:
			{
				log.Println("resource already exists")
				return err
			}
		default:
			{
				return err
			}
		}
	}

	return err
}
