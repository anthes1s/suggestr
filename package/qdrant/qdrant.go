package qdrant

import (
	"context"
	"fmt"
	"log"
	"strconv"

	"github.com/anthes1s/suggestr/internal/movies"
	oai "github.com/anthes1s/suggestr/package/openai"
	qdr "github.com/qdrant/go-client/qdrant"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const (
	Cosine = qdr.Distance_Cosine
)

const (
	CollectionMovie = "movie"
)

type Distance qdr.Distance

type Qdrant struct {
	client *qdr.Client
	oai    *oai.OpenAI
	Config *Config
}

type Collection struct {
	Name       string
	VectorSize uint64
	Distance   qdr.Distance
}

type Config struct {
	Host        string
	Port        string
	APIKey      string
	Collections []Collection
}

func New(ctx context.Context, oai *oai.OpenAI, cfg *Config) (*Qdrant, error) {
	var q Qdrant

	q.Config = cfg

	port, err := strconv.Atoi(cfg.Port)
	if err != nil {
		return nil, err
	}

	client, err := qdr.NewClient(&qdr.Config{
		APIKey: cfg.APIKey,
		Host:   cfg.Host,
		Port:   port,
	})
	if err != nil {
		return nil, err
	}
	q.client = client

	if err := q.assertCollections(ctx, q.Config.Collections); err != nil {
		return nil, err
	}

	if oai == nil {
		return nil, fmt.Errorf("openai client is not initialized or was not passed into constructor correctly")
	}
	q.oai = oai

	return &q, nil
}

func (q *Qdrant) UpsertMovie(ctx context.Context, movie *movies.MovieWithGenres) error {
	p, err := q.client.Get(ctx, &qdr.GetPoints{
		CollectionName: "movie",
		Ids: []*qdr.PointId{
			qdr.NewIDUUID(movie.ID),
		},
	})
	if err != nil {
		return err
	}
	if len(p) > 0 {
		log.Printf("movie with ID %s is already indexed, skipping...", movie.ID)
		return nil
	}

	vector, err := q.oai.CreateMovieEmbedding(ctx, movie)
	if err != nil {
		return err
	}

	f32vector := toFloat32(vector)
	genres := movies.FlatGenres(movie.Genres)

	if _, err := q.client.Upsert(ctx, &qdr.UpsertPoints{
		CollectionName: "movie",
		Points: []*qdr.PointStruct{
			{
				Id:      qdr.NewIDUUID(movie.ID),
				Vectors: qdr.NewVectors(f32vector...),
				Payload: qdr.NewValueMap(map[string]any{
					"name":     movie.Name,
					"genres":   genres,
					"overview": movie.Overview,
				}),
			},
		},
	}); err != nil {
		return err
	}

	return nil
}

func (q *Qdrant) createCollection(ctx context.Context, c *Collection) error {
	if err := q.client.CreateCollection(ctx, &qdr.CreateCollection{
		CollectionName: c.Name,
		VectorsConfig: qdr.NewVectorsConfig(&qdr.VectorParams{
			Size:     c.VectorSize,
			Distance: c.Distance,
		}),
	}); err != nil {
		err = handleCollectionAlreadyExists(err)
		return err
	}

	return nil
}

func (q *Qdrant) assertCollections(ctx context.Context, collections []Collection) error {
	for _, v := range collections {
		if err := q.createCollection(ctx, &v); err != nil {
			return err
		}
	}

	return nil
}

func handleCollectionAlreadyExists(err error) error {
	if st, ok := status.FromError(err); ok {
		if st.Code() == codes.AlreadyExists {
			return nil
		}
	}

	return err
}

func toFloat32(input []float64) []float32 {
	output := make([]float32, len(input))
	for i, v := range input {
		output[i] = float32(v)
	}

	return output
}
