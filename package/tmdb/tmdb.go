package tmdb

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"
)

const (
	tmdbBaseURL = "https://api.themoviedb.org/3"
)

var accessToken = os.Getenv("TMDB_API_ACCESS_TOKEN")

type TMDB struct {
	client *http.Client
}

type RawPayload struct {
	TMDBID int             `json:"id"`
	IMDBID string          `json:"imdb_id"`
	Raw    json.RawMessage `json:"-"`
}

type DiscoverResponse struct {
	Page         int               `json:"page"`
	TotalPages   int               `json:"total_pages"`
	TotalResults int               `json:"total_results"`
	Results      []DiscoverResults `json:"results"`
}

type DiscoverResults struct {
	Adult            bool    `json:"adult"`
	BackdropPath     string  `json:"backdrop_path"`
	GenreIDs         []int   `json:"genre_ids"`
	ID               int     `json:"id"`
	OriginalLanguage string  `json:"original_language"`
	OriginalTitle    string  `json:"original_title"`
	Overview         string  `json:"overview"`
	Popularity       float64 `json:"popularity"`
	PosterPath       string  `json:"poster_path"`
	ReleaseDate      string  `json:"release_date"`
	Title            string  `json:"title"`
	Video            bool    `json:"video"`
	VoteAverage      float64 `json:"vote_average"`
	VoteCount        int     `json:"vote_count"`
}

func New(c *http.Client) (*TMDB, error) {
	if c == nil {
		c = &http.Client{
			Timeout: 5 * time.Second,
		}
	}

	return &TMDB{
		client: c,
	}, nil
}

func (t *TMDB) GetPopularMoviesIDs(ctx context.Context, page int) (*struct {
	CurrentPage int
	MaxPages    int
	IDs         []string
}, error,
) {
	url := fmt.Sprintf("%s/discover/movie?include_adult=true&page=%v&sort_by=popularity.desc", tmdbBaseURL, page)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}

	token := fmt.Sprintf("Bearer %s", accessToken)
	req.Header.Add("Accept", "application/json")
	req.Header.Add("Authorization", token)

	res, err := t.client.Do(req)
	if err != nil {
		log.Printf("error occurred when making a request to tmdb: %v", err)
		return nil, err
	}
	defer func() {
		if err = res.Body.Close(); err != nil {
			log.Printf("error occurred when closing a response body: %v", err)
		}
	}()

	switch res.StatusCode {
	case http.StatusOK:
	default:
		return nil, fmt.Errorf("unexpected status returned %d", res.StatusCode)
	}

	raw, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}

	var r DiscoverResponse
	if err := json.Unmarshal(raw, &r); err != nil {
		return nil, err
	}

	ids := make([]string, len(r.Results))
	for i, v := range r.Results {
		ids[i] = strconv.Itoa(v.ID)
	}

	return &struct {
		CurrentPage int
		MaxPages    int
		IDs         []string
	}{
		CurrentPage: r.Page,
		MaxPages:    r.TotalPages,
		IDs:         ids,
	}, nil
}

func (t *TMDB) GetMovie(ctx context.Context, tmdbID string) (*RawPayload, error) {
	url := fmt.Sprintf("%s/movie/%s?append_to_response=keywords&language=en-US", tmdbBaseURL, tmdbID)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}

	token := fmt.Sprintf("Bearer %s", accessToken)
	req.Header.Add("Accept", "application/json")
	req.Header.Add("Authorization", token)

	res, err := t.client.Do(req)
	if err != nil {
		log.Printf("error occurred when making a request to tmdb: %v", err)
		return nil, err
	}

	switch res.StatusCode {
	case http.StatusOK:
	case http.StatusNotFound:
		return nil, fmt.Errorf("tmdb: movie with id %s was not found", tmdbID)
	default:
		return nil, fmt.Errorf("tmdb: unexpected status %d", res.StatusCode)
	}

	defer func() {
		if err = res.Body.Close(); err != nil {
			log.Printf("error occurred when closing a response body: %v", err)
		}
	}()

	raw, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}

	var p RawPayload
	if err := json.Unmarshal(raw, &p); err != nil {
		return nil, err
	}
	p.Raw = raw

	return &p, nil
}
