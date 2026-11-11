package oai

import (
	"context"
	"fmt"
	"strings"

	"github.com/anthes1s/suggestr/internal/movies"
	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
)

type OpenAI struct {
	client *openai.Client
	Config *Config
}

type Config struct {
	APIKey string
}

func New(cfg *Config) (*OpenAI, error) {
	c := openai.NewClient(
		option.WithAPIKey(cfg.APIKey),
	)

	return &OpenAI{
		client: &c,
		Config: cfg,
	}, nil
}

func (oai *OpenAI) CreateMovieEmbedding(ctx context.Context, movie *movies.Movie) ([]float64, error) {
	genres := movies.FlatGenres(movie.Genres)
	keywords := movies.FlatKeywords(movie.Keywords)

	sentence := fmt.Sprintf(
		"%s. Genres: %s. Overview: %s. Keywords: %s",
		movie.Name,
		strings.Join(genres, ", "),
		movie.Overview,
		strings.Join(keywords, ", "),
	)

	r, err := oai.client.Embeddings.New(
		ctx,
		openai.EmbeddingNewParams{
			Model: openai.EmbeddingModelTextEmbedding3Small,
			Input: openai.EmbeddingNewParamsInputUnion{
				OfString: openai.String(sentence),
			},
		},
		option.WithMaxRetries(10),
	)
	if err != nil {
		return nil, err
	}

	return r.Data[0].Embedding, nil
}
