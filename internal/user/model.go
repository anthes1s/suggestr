package user

import (
	"time"

	"github.com/anthes1s/suggestr/internal/movies"
)

type User struct {
	ID        string    `json:"id" db:"id"`
	Name      string    `json:"name" db:"name"`
	Avatar    *string   `json:"avatar" db:"avatar"`
	Email     string    `json:"email" db:"email"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

type SavedMovie struct {
	ID         string             `json:"id" db:"id"`
	MovieID    string             `json:"movie_id" db:"movie_id"`
	Name       string             `json:"name" db:"name"`
	Poster     *string            `json:"poster" db:"poster"`
	Status     movies.WatchStatus `json:"status" db:"status"`
	UserReview *string            `json:"user_review" db:"user_review"`
	UserRating *int               `json:"user_rating" db:"user_rating"`
	WatchedAt  *time.Time         `json:"watched_at" db:"watched_at"`
	CreatedAt  time.Time          `json:"created_at" db:"created_at"`
}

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
