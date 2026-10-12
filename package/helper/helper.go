package helper

import (
	"errors"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5/pgconn"
)

func GetJSON[T any](c *gin.Context) (*T, error) {
	var data T
	if err := c.ShouldBindJSON(&data); err != nil {
		return nil, err
	}

	return &data, nil
}

func HandlePgError(err error) error {
	if pgErr, bool := errors.AsType[*pgconn.PgError](err); bool {
		switch pgErr.Code {
		case pgerrcode.UniqueViolation:
			{
				log.Println("resource already exists, skipping")
				return nil
			}
		default:
			{
				return err
			}
		}
	}

	return err
}
