package main

import (
	"log"
	"os"

	"github.com/anthes1s/suggestr/internal/auth"
	"github.com/anthes1s/suggestr/internal/database"
	"github.com/anthes1s/suggestr/internal/hasher"
	"github.com/anthes1s/suggestr/internal/server"
)

var (
	PORT         = os.Getenv("PORT")
	DATABASE_URL = os.Getenv("DATABASE_URL")
)

func main() {
	config := &server.ServerConfig{
		Port: PORT,
		CORS: nil,
	}

	server, err := server.New(config)
	if err != nil {
		log.Fatalf("failed to initialize server: %v", err)
	}

	db, err := database.New(&database.DatabaseConfig{
		URL: os.Getenv("DATABASE_URL"),
	})
	if err != nil {
		if DATABASE_URL == "" {
			log.Fatalf("failed to initialize database: DATABASE_URL is missing")
		}

		log.Fatalf("failed to initialize database: %v", err)
	}

	hasher, err := hasher.New(nil)
	if err != nil {
		log.Fatalf("failed to initialize hasher: %v", err)
	}

	auth, err := auth.New(server.RootGroup, db, hasher)
	if err != nil {
		log.Fatalf("failed to initialize auth router: %v", err)
	}

	if err := server.RegisterRouters(auth); err != nil {
		log.Fatalf("failed to register routers: %v", err)
	}

	if err := db.RunMigrations(); err != nil {
		log.Fatalf("failed to run migrations: %v", err)
	}

	if err := server.Run(); err != nil {
		log.Fatalf("failed to launch server: %v", err)
	}
}
