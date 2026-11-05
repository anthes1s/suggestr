package qdrant

import (
	"context"
	"strconv"

	"github.com/anthes1s/suggestr/internal/movies"
	qdr "github.com/qdrant/go-client/qdrant"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const (
	Cosine = qdr.Distance_Cosine
)

type Distance qdr.Distance

type Qdrant struct {
	client *qdr.Client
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

func New(ctx context.Context, cfg *Config) (*Qdrant, error) {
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

	return &q, nil
}

func (q *Qdrant) UpsertMovie(ctx context.Context, movie *movies.Movie) error {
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
