package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/anthes1s/suggestr/internal/auth"
	"github.com/anthes1s/suggestr/internal/database"
	"github.com/anthes1s/suggestr/internal/indexer"
	"github.com/anthes1s/suggestr/internal/movies"
	"github.com/anthes1s/suggestr/internal/reviews"
	"github.com/anthes1s/suggestr/internal/user"
	"github.com/anthes1s/suggestr/package/cache"
	"github.com/anthes1s/suggestr/package/hasher"
	"github.com/anthes1s/suggestr/package/kafka"
	oai "github.com/anthes1s/suggestr/package/openai"
	"github.com/anthes1s/suggestr/package/qdrant"
	"github.com/anthes1s/suggestr/package/s3"
	"github.com/anthes1s/suggestr/package/server"
	"github.com/anthes1s/suggestr/package/tmdb"
)

var (
	port        = os.Getenv("PORT")
	databaseURL = os.Getenv("DATABASE_URL")
	redisURL    = os.Getenv("REDIS_URL")
)

func main() {
	if err := run(); err != nil {
		log.Fatalf("%v", err)
	}
}

func run() error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	config := &server.ServerConfig{
		Port: port,
		CORS: nil,
	}

	server, err := server.New(config)
	if err != nil {
		return fmt.Errorf("failed to initialize server: %v", err)
	}

	db, err := database.New(ctx, &database.Config{
		URL: os.Getenv("DATABASE_URL"),
	})
	if err != nil {
		if databaseURL == "" {
			return fmt.Errorf("failed to initialize database: DATABASE_URL is missing")
		}

		return fmt.Errorf("failed to initialize database: %v", err)
	}

	hasher, err := hasher.New(nil)
	if err != nil {
		return fmt.Errorf("failed to initialize hasher: %v", err)
	}

	cache, err := cache.New(&cache.Config{
		URL: redisURL,
		TTL: 5 * time.Minute,
	})
	if err != nil {
		return fmt.Errorf("failed to initialize cache: %v", err)
	}

	tmdb, err := tmdb.New(&http.Client{
		Timeout: 5 * time.Second,
	})
	if err != nil {
		return fmt.Errorf("failed to initialize tmdb: %v", err)
	}

	s3client, err := s3.New(ctx, &s3.Config{
		URL:       os.Getenv("AWS_S3_URL"),
		Region:    os.Getenv("AWS_REGION"),
		AccessKey: os.Getenv("AWS_ACCESS_KEY_ID"),
		SecretKey: os.Getenv("AWS_SECRET_ACCESS_KEY"),
		Buckets: []s3.Bucket{
			{Name: "avatars", Public: true},
		},
	})
	if err != nil {
		return fmt.Errorf("failed to initialized s3 client: %v", err)
	}

	if err = s3client.Ping(ctx); err != nil {
		return fmt.Errorf("failed to initialize s3client: failed to ListBuckets %v", err)
	}

	openai, err := oai.New(&oai.Config{
		APIKey: os.Getenv("OPENAI_API_KEY"),
	})
	if err != nil {
		return fmt.Errorf("failed to initialize openai client: %v", err)
	}

	qdr, err := qdrant.New(ctx, openai, &qdrant.Config{
		Host:   os.Getenv("QDRANT_HOST"),
		Port:   os.Getenv("QDRANT_PORT"),
		APIKey: os.Getenv("QDRANT_API_KEY"),
		Collections: []qdrant.Collection{
			{Name: "movie", VectorSize: 1536, Distance: qdrant.Cosine},
		},
	})
	if err != nil {
		return fmt.Errorf("failed to initialize qdrant: %v", err)
	}

	auth, err := auth.New(server.RootGroup, db, hasher, cache)
	if err != nil {
		return fmt.Errorf("failed to initialize auth router: %v", err)
	}

	mov, err := movies.New(server.RootGroup, db, tmdb, cache)
	if err != nil {
		return fmt.Errorf("failed to initialize movies router: %v", err)
	}

	user, err := user.New(server.RootGroup, db, cache, s3client)
	if err != nil {
		return fmt.Errorf("failed to initialize user router: %v", err)
	}

	rev, err := reviews.New(server.RootGroup, db, cache)
	if err != nil {
		return fmt.Errorf("failed to initialize reviews router: %v", err)
	}

	if err := server.RegisterRouters(auth, mov, user, rev); err != nil {
		return fmt.Errorf("failed to register routers: %v", err)
	}

	if err := db.RunMigrations(); err != nil {
		return fmt.Errorf("failed to run migrations: %v", err)
	}

	go runConsumers(qdr)
	go runSeeder(mov)

	if err := server.Run(); err != nil {
		return fmt.Errorf("failed to launch server: %v", err)
	}

	return nil
}

func runConsumers(q *qdrant.Qdrant) {
	kfkMovieClient, err := kafka.New(&kafka.Config{
		Topics: []string{kafka.TopicMovie},
		Hosts:  []string{os.Getenv("KAFKA_URL")},
		Group:  "movie.qdrant",
	})
	if err != nil {
		panic(fmt.Errorf("failed to launch kafka movie topic client: %v", err))
	}

	qdrMovieConsumer, err := indexer.NewQdrantMovieConsumer(&indexer.QdrantMovieConsumerConfig{
		Kafka:  kfkMovieClient,
		Qdrant: q,
	})
	if err != nil {
		panic(fmt.Errorf("failed to launch kafka movie topic client: %v", err))
	}

	qdrMovieConsumer.Run(context.Background())
}

func runSeeder(m *movies.Router) {
	log.Println("started seeding")
	if err := m.FileSeed(context.Background(), "/app/internal/database/movie_ids_11_05_2026.json"); err != nil {
		log.Printf("seeder failed. seeding stopped.\nerror: %v", err)
		return
	}
}
