package reviews

import "time"

type Review struct {
	ID        string    `json:"id" db:"id"`
	UserID    string    `json:"user_id" db:"user_id"`
	MovieID   string    `json:"movie_id" db:"movie_id"`
	Name      string    `json:"name" db:"name"`
	Text      string    `json:"text" db:"text"`
	Rating    int       `json:"rating" db:"rating"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

type CreateReviewRequest struct {
	Text   string `json:"text"`
	Rating int    `json:"rating"`
}

type EditReviewRequest struct {
	Text   string `json:"text"`
	Rating int    `json:"rating"`
}
