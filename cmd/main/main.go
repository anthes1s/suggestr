package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/anthes1s/suggestr/internal/auth"
	"github.com/anthes1s/suggestr/internal/cache"
	"github.com/anthes1s/suggestr/internal/database"
	"github.com/anthes1s/suggestr/internal/hasher"
	"github.com/anthes1s/suggestr/internal/server"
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
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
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

	auth, err := auth.New(server.RootGroup, db, hasher, cache)
	if err != nil {
		return fmt.Errorf("failed to initialize auth router: %v", err)
	}

	if err := server.RegisterRouters(auth); err != nil {
		return fmt.Errorf("failed to register routers: %v", err)
	}

	if err := db.RunMigrations(); err != nil {
		return fmt.Errorf("failed to run migrations: %v", err)
	}

	if err := server.Run(); err != nil {
		return fmt.Errorf("failed to launch server: %v", err)
	}

	return nil
}
