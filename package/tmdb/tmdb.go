package tmdb

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
)

const (
	tmdbMoviesBaseURL = "https://api.themoviedb.org/3/movie"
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

func New(c *http.Client) (*TMDB, error) {
	return &TMDB{
		client: c,
	}, nil
}

func (t *TMDB) GetMovie(ctx context.Context, tmdbID string) (*RawPayload, error) {
	url := fmt.Sprintf("%s/%s", tmdbMoviesBaseURL, tmdbID)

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
