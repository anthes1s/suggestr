package main

import (
	"log"

	"github.com/anthes1s/suggestr/internal/auth"
	"github.com/anthes1s/suggestr/internal/server"
)

func main() {
	config := &server.ServerConfig{
		Port: 8080,
		CORS: nil,
	}

	server, err := server.New(config)
	if err != nil {
		log.Fatalf("failed to initialize server: %v", err)
	}

	auth, err := auth.New(server.RootGroup)
	if err != nil {
		log.Fatalf("failed to initialize auth router: %v", err)
	}

	if err := server.RegisterRouters(auth); err != nil {
		log.Fatalf("failed to register routers: %v", err)
	}

	if err := server.Run(); err != nil {
		log.Fatalf("failed to launch server: %v", err)
	}
}
