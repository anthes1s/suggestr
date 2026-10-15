package user

import (
	"time"

	"github.com/anthes1s/suggestr/internal/movies"
)

type SavedMovie struct {
	ID        string             `json:"id" db:"id"`
	MovieID   string             `json:"movie_id" db:"movie_id"`
	Name      string             `json:"name" db:"name"`
	Status    movies.WatchStatus `json:"status" db:"status"`
	CreatedAt time.Time          `json:"created_at" db:"created_at"`
}
