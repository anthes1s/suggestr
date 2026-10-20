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
	"github.com/anthes1s/suggestr/internal/movies"
	"github.com/anthes1s/suggestr/internal/reviews"
	"github.com/anthes1s/suggestr/internal/user"
	"github.com/anthes1s/suggestr/package/cache"
	"github.com/anthes1s/suggestr/package/hasher"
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

	auth, err := auth.New(server.RootGroup, db, hasher, cache)
	if err != nil {
		return fmt.Errorf("failed to initialize auth router: %v", err)
	}

	mov, err := movies.New(server.RootGroup, db, tmdb)
	if err != nil {
		return fmt.Errorf("failed to initialize movies router: %v", err)
	}

	user, err := user.New(server.RootGroup, db, cache)
	if err != nil {
		return fmt.Errorf("failed to initialize user router: %v", err)
	}

	rev, err := reviews.New(server.RootGroup, db)
	if err != nil {
		return fmt.Errorf("failed to initialize reviews router: %v", err)
	}

	if err := server.RegisterRouters(auth, mov, user, rev); err != nil {
		return fmt.Errorf("failed to register routers: %v", err)
	}

	if err := db.RunMigrations(); err != nil {
		return fmt.Errorf("failed to run migrations: %v", err)
	}

	go mov.Seed(ctx)

	if err := server.Run(); err != nil {
		return fmt.Errorf("failed to launch server: %v", err)
	}

	return nil
}
