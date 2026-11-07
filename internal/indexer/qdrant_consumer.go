package indexer

import (
	"context"
	"log"
	"slices"

	"github.com/anthes1s/suggestr/internal/movies"
	"github.com/anthes1s/suggestr/package/kafka"
	"github.com/anthes1s/suggestr/package/qdrant"
)

type QdrantMovieConsumer struct {
	Kafka  *kafka.Kafka
	Qdrant *qdrant.Qdrant
}

func NewQdrantMovieConsumer(q *qdrant.Qdrant, kc *kafka.Config) (*QdrantMovieConsumer, error) {
	k, err := kafka.New(kc)
	if err != nil {
		return nil, err
	}

	return &QdrantMovieConsumer{
		Kafka:  k,
		Qdrant: q,
	}, nil
}

func (qc *QdrantMovieConsumer) Run(ctx context.Context) {
	if slices.Contains(qc.Kafka.Config.Topics, kafka.TopicMovie) {
		resChannel, errChannel := kafka.Consume[movies.MovieWithGenres](ctx, qc.Kafka)
		for resChannel != nil || errChannel != nil {
			select {
			case res, ok := <-resChannel:
				{
					if !ok {
						resChannel = nil
						continue
					}

					if err := qc.Qdrant.UpsertMovie(ctx, &res); err != nil {
						log.Printf("failed to upsert a movie into qdrant collection: %v", err)
					}
				}
			case err, ok := <-errChannel:
				{
					if !ok {
						errChannel = nil
						continue
					}
					log.Printf("failed to retrieved a message from %s using %s: %v", qc.Kafka.Config.Topics, qc.Kafka.Config.Group, err)
				}
			}
		}
		log.Println("qdrant movie consumer stopped")
	}
}
