package helper

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"

	"github.com/anthes1s/suggestr/internal/database"
	"github.com/anthes1s/suggestr/package/cache"
	"github.com/anthes1s/suggestr/package/hasher"
	oai "github.com/anthes1s/suggestr/package/openai"
	"github.com/anthes1s/suggestr/package/qdrant"
	"github.com/anthes1s/suggestr/package/s3"
	"github.com/anthes1s/suggestr/package/server"
	"github.com/anthes1s/suggestr/package/tmdb"
)

func InitInfra(ctx context.Context, t testing.TB) *Infrastructure {
	t.Helper()

	rustfsC, err := InitRustfs(ctx)
	if err != nil {
		t.Fatalf("error occurred while initializing rustfs: %v", err)
	}

	s3client, err := s3.New(ctx, &s3.Config{
		URL:       fmt.Sprintf("http://%s:%s", rustfsC.Host, rustfsC.Port),
		Region:    "us-east-1",
		AccessKey: RustfsEnv["RUSTFS_ACCESS_KEY"],
		SecretKey: RustfsEnv["RUSTFS_SECRET_KEY"],
		Buckets: []s3.Bucket{
			{Name: "avatars", Public: true},
		},
	})
	if err != nil {
		t.Fatalf("error occurred while initializing s3: %v", err)
	}

	server, err := InitServer()
	if err != nil {
		t.Fatalf("error occurred while initializing server: %v", err)
	}

	psqlC, err := InitPostgres(ctx)
	testcontainers.CleanupContainer(t, psqlC.Container)
	if err != nil {
		t.Fatalf("error occurred while initializing postgres: %v", err)
	}

	valkeyC, err := InitValkey(ctx)
	testcontainers.CleanupContainer(t, valkeyC.Container)
	if err != nil {
		t.Fatalf("error occurred while initializing valkey: %v", err)
	}

	db, err := database.New(ctx, &database.Config{
		URL: fmt.Sprintf(
			"postgres://%s:%s@%s:%s/%s?sslmode=disable",
			PsqlEnv["POSTGRES_USER"],
			PsqlEnv["POSTGRES_PASSWORD"],
			psqlC.Host,
			psqlC.Port,
			PsqlEnv["POSTGRES_DB"],
		),
	})
	if err != nil {
		t.Fatalf("error occurred while initializing postgres: %v", err)
	}
	t.Cleanup(db.Pool.Close)

	err = db.RunMigrations()
	if err != nil {
		t.Fatalf("error occurred while running migrations: %v", err)
	}

	hasher, err := hasher.New(nil)
	if err != nil {
		t.Fatalf("error occurred while initializing hasher: %v", err)
	}

	cache, err := cache.New(&cache.Config{
		URL: fmt.Sprintf("redis://%s:%s", valkeyC.Host, valkeyC.Port),
	})
	if err != nil {
		t.Fatalf("error occurred while initializing valkey: %v", err)
	}
	t.Cleanup(func() {
		err = cache.Client.Close()
		if err != nil {
			t.Errorf("error occurred while closing the connection with valkey: %v", err)
		}
	})

	tmdb, err := tmdb.New(nil)
	if err != nil {
		t.Fatalf("error occurred while initializing tmdb: %v", err)
	}

	oai, err := oai.New(&oai.Config{
		APIKey: os.Getenv("OPENAI_API_KEY"),
	})
	if err != nil {
		t.Fatalf("error occurred while initializing openai: %v", err)
	}

	qdrant, err := qdrant.New(ctx, oai, &qdrant.Config{
		Host:   os.Getenv("QDRANT_HOST"),
		Port:   os.Getenv("QDRANT_PORT"),
		APIKey: os.Getenv("QDRANT_API_KEY"),
		Collections: []qdrant.Collection{
			{Name: "movie", Distance: qdrant.Cosine, VectorSize: 1536},
		},
	})

	return &Infrastructure{
		TMDB:     tmdb,
		Qdrant:   qdrant,
		Server:   server,
		Database: db,
		Hasher:   hasher,
		Cache:    cache,
		Postgres: psqlC,
		Valkey:   valkeyC,
		S3Client: s3client,
		Rustfs:   rustfsC,
	}
}

func InitPostgres(ctx context.Context) (*PostgresContainer, error) {
	container, err := testcontainers.Run(
		ctx, PsqlImage,
		testcontainers.WithExposedPorts(PsqlPort),
		testcontainers.WithEnv(PsqlEnv),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").WithOccurrence(2).WithStartupTimeout(30*time.Second),
		),
	)
	if err != nil {
		return nil, err
	}

	dbHost, err := container.Host(ctx)
	if err != nil {
		return nil, err
	}

	dbPort, err := container.MappedPort(ctx, PsqlPort)
	if err != nil {
		return nil, err
	}

	return &PostgresContainer{
		Container: container,
		Host:      dbHost,
		Port:      dbPort.Port(),
	}, nil
}

func InitValkey(ctx context.Context) (*ValkeyContainer, error) {
	container, err := testcontainers.Run(
		ctx, ValkeyImage,
		testcontainers.WithExposedPorts(ValkeyPort),
		testcontainers.WithWaitStrategy(
			wait.ForLog("Ready to accept connections").WithStartupTimeout(30*time.Second),
		),
	)
	if err != nil {
		return nil, err
	}

	host, err := container.Host(ctx)
	if err != nil {
		return nil, err
	}

	port, err := container.MappedPort(ctx, ValkeyPort)
	if err != nil {
		return nil, err
	}

	return &ValkeyContainer{
		Container: container,
		Host:      host,
		Port:      port.Port(),
	}, nil
}

func InitRustfs(ctx context.Context) (*RustfsContainer, error) {
	container, err := testcontainers.Run(
		ctx, RustfsImage,
		testcontainers.WithExposedPorts(RustfsPort),
		testcontainers.WithEnv(RustfsEnv),
		testcontainers.WithWaitStrategy(
			wait.ForHTTP("/health").
				WithPort(RustfsPort).
				WithStartupTimeout(30*time.Second),
		),
	)
	if err != nil {
		return nil, err
	}

	host, err := container.Host(ctx)
	if err != nil {
		return nil, err
	}

	port, err := container.MappedPort(ctx, RustfsPort)
	if err != nil {
		return nil, err
	}

	return &RustfsContainer{
		Container: container,
		Host:      host,
		Port:      port.Port(),
	}, nil
}

func InitServer() (*server.Server, error) {
	gin.SetMode(gin.TestMode)
	handler := gin.Default()

	config := &server.ServerConfig{
		Engine: handler,
		Port:   Port,
		CORS:   nil,
	}

	server, err := server.New(config)
	if err != nil {
		return nil, err
	}

	return server, nil
}
