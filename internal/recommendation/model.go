package recommendation

import (
	"time"

	"github.com/anthes1s/suggestr/internal/movies"
)

type Recommendation struct {
	ID        string        `json:"id" db:"id"`
	UserID    string        `json:"user_id" db:"user_id"`
	MovieID   string        `json:"movie_id" db:"movie_id"`
	Movie     *movies.Movie `json:"movie" db:"movie"`
	Status    string        `json:"status" db:"status"`
	CreatedAt time.Time     `json:"created_at" db:"created_at"`
	UpdatedAt time.Time     `json:"updated_at" db:"updated_at"`
}

const (
	statusAccepted RecommendationStatus = "accepted"
	statusRejected RecommendationStatus = "rejected"
)

type RecommendationStatus string
