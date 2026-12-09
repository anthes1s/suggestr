package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/anthes1s/suggestr/internal/indexer"
	"github.com/anthes1s/suggestr/package/kafka"
	oai "github.com/anthes1s/suggestr/package/openai"
	"github.com/anthes1s/suggestr/package/qdrant"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	openaiClient, err := oai.New(&oai.Config{
		APIKey: os.Getenv("OPENAI_API_KEY"),
	})
	if err != nil {
		log.Fatalf(`failed to initialize openai client: %v`, err)
	}

	qdrant, err := qdrant.New(ctx, openaiClient, &qdrant.Config{
		Host:   os.Getenv("QDRANT_HOST"),
		Port:   os.Getenv("QDRANT_PORT"),
		APIKey: os.Getenv("QDRANT_API_KEY"),
		Collections: []qdrant.Collection{
			{Name: qdrant.CollectionMovie, VectorSize: 1536, Distance: qdrant.Cosine},
		},
	})
	if err != nil {
		log.Fatalf(`failed to initialize qdrant client: %v`, err)
	}

	qdrMovieConsumer, err := indexer.NewQdrantMovieConsumer(qdrant, &kafka.Config{
		Hosts:  []string{os.Getenv("KAFKA_URL")},
		Topics: []string{kafka.TopicMovie},
		Group:  "movie.qdrant",
	})
	if err != nil {
		panic(fmt.Errorf("failed to launch kafka movie topic client: %v", err))
	}

	qdrMovieConsumer.Run(context.Background())
}
