package server

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

type Router interface {
	Register() error
}

type ServerConfig struct {
	Server *http.Server
	Engine *gin.Engine
	Port   string
	CORS   *cors.Config
}

type Server struct {
	Server    *http.Server
	Engine    *gin.Engine
	RootGroup *gin.RouterGroup
	Config    *ServerConfig
}

func New(config *ServerConfig) (*Server, error) {
	if config.Engine == nil {
		config.Engine = gin.Default()
	}

	if config.Server == nil {
		config.Server = &http.Server{
			Handler:           config.Engine,
			Addr:              fmt.Sprintf(":%s", os.Getenv("PORT")),
			ReadHeaderTimeout: 1 * time.Second,
		}
	}

	root := config.Engine.Group("/api/v1")

	if config.CORS != nil {
		config.Engine.Use(cors.New(*config.CORS))
	}

	if config.CORS == nil {
		config.Engine.Use(cors.Default())
	}

	return &Server{
		Server:    config.Server,
		Engine:    config.Engine,
		Config:    config,
		RootGroup: root,
	}, nil
}

func (s *Server) Run() error {
	errChannel := make(chan error, 1)

	go func() {
		if err := s.Server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			errChannel <- err
		}
		close(errChannel)
	}()

	s.handleShutdown()

	return <-errChannel
}

func (s *Server) RegisterRouters(routers ...Router) error {
	for _, r := range routers {
		if err := r.Register(); err != nil {
			return fmt.Errorf("error occurred during routers initialization: %w", err)
		}
	}

	return nil
}

func (s *Server) handleShutdown() {
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Printf("gracefully shutting server down...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()

	if err := s.Server.Shutdown(ctx); err != nil {
		log.Printf("server shutdown: %v", err)
	}
}
