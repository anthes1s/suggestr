package movies

import (
	"encoding/json"
	"fmt"
	"time"
)

const (
	WatchStatusPlanned  WatchStatus = "planned"
	WatchStatusWatching WatchStatus = "watching"
	WatchStatusFinished WatchStatus = "finished"
)

type WatchStatus string

type Movie struct {
	ID             string    `json:"id" db:"id"`
	TMDBID         string    `json:"tmdb_id" db:"tmdb_id"`
	IMDBID         string    `json:"imdb_id" db:"imdb_id"`
	Name           string    `json:"name" db:"name"`
	Overview       string    `json:"overview" db:"overview"`
	Poster         string    `json:"poster" db:"poster"`
	IMDBRating     float32   `json:"imdb_rating" db:"imdb_rating"`
	SuggestrRating *float32  `json:"suggestr_rating" db:"suggestr_rating"`
	CreatedAt      time.Time `json:"created_at" db:"created_at"`
	UpdatedAt      time.Time `json:"updated_at" db:"updated_at"`
}

type MovieWithGenres struct {
	ID             string    `json:"id" db:"id"`
	TMDBID         string    `json:"tmdb_id" db:"tmdb_id"`
	IMDBID         string    `json:"imdb_id" db:"imdb_id"`
	Name           string    `json:"name" db:"name"`
	Genres         []Genre   `json:"genres" db:"genres"`
	Overview       string    `json:"overview" db:"overview"`
	Poster         string    `json:"poster" db:"poster"`
	IMDBRating     float32   `json:"imdb_rating" db:"imdb_rating"`
	SuggestrRating *float32  `json:"suggestr_rating" db:"suggestr_rating"`
	CreatedAt      time.Time `json:"created_at" db:"created_at"`
	UpdatedAt      time.Time `json:"updated_at" db:"updated_at"`
}

type Genre struct {
	ID     string `json:"id" db:"id"`
	Name   string `json:"name" db:"name"`
	TMDBID string `json:"tmdb_id" db:"tmdb_id"`
}

func (ws WatchStatus) IsValid() bool {
	switch ws {
	case WatchStatusPlanned, WatchStatusWatching, WatchStatusFinished:
		{
			return true
		}
	}
	return false
}

func (ws *WatchStatus) UnmarshalJSON(b []byte) error {
	var s string
	if err := json.Unmarshal(b, &s); err != nil {
		return err
	}

	status := WatchStatus(s)
	if !status.IsValid() {
		return fmt.Errorf("invalid watch status")
	}

	*ws = status

	return nil
}
