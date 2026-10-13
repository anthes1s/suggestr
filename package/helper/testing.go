package helper

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"

	"github.com/anthes1s/suggestr/internal/database"
	"github.com/anthes1s/suggestr/package/cache"
	"github.com/anthes1s/suggestr/package/hasher"
	"github.com/anthes1s/suggestr/package/server"
)

func InitInfra(ctx context.Context, t testing.TB) *Infrastructure {
	t.Helper()

	server, err := InitServer()
	if err != nil {
		t.Fatalf("error occurred while initializing server: %v", err)
	}

	psqlC, err := InitPostgres(ctx)
	testcontainers.CleanupContainer(t, psqlC)
	if err != nil {
		t.Fatalf("error occurred while initializing postgres: %v", err)
	}

	valkeyC, err := InitValkey(ctx)
	testcontainers.CleanupContainer(t, valkeyC)
	if err != nil {
		t.Fatalf("error occurred while initializing valkey: %v", err)
	}

	dbHost, err := psqlC.Host(ctx)
	if err != nil {
		t.Fatalf("error occurred when attempting to get psql hostname: %v", err)
	}

	dbPort, err := psqlC.MappedPort(ctx, PsqlPort)
	if err != nil {
		t.Fatalf("error occurred when attempting to get psql mapped port: %v", err)
	}

	valkeyHost, err := valkeyC.Host(ctx)
	if err != nil {
		t.Fatalf("error occurred when attempting to get valkey hostname: %v", err)
	}

	valkeyPort, err := valkeyC.MappedPort(ctx, ValkeyPort)
	if err != nil {
		t.Fatalf("error occurred when attempting to get valkey mapped port: %v", err)
	}

	db, err := database.New(ctx, &database.Config{
		URL: fmt.Sprintf(
			"postgres://%s:%s@%s:%s/%s?sslmode=disable",
			PsqlEnv["POSTGRES_USER"],
			PsqlEnv["POSTGRES_PASSWORD"],
			dbHost,
			dbPort.Port(),
			PsqlEnv["POSTGRES_DB"],
		),
	})
	t.Cleanup(db.Pool.Close)
	if err != nil {
		t.Fatalf("error occurred while initializing postgres: %v", err)
	}

	err = db.RunMigrations()
	if err != nil {
		t.Fatalf("error occurred while running migrations: %v", err)
	}

	hasher, err := hasher.New(nil)
	if err != nil {
		t.Fatalf("error occurred while initializing hasher: %v", err)
	}

	cache, err := cache.New(&cache.Config{
		URL: fmt.Sprintf("redis://%s:%s", valkeyHost, valkeyPort.Port()),
	})
	t.Cleanup(func() {
		err = cache.Client.Close()
		if err != nil {
			t.Errorf("error occurred while closing the connection with valkey: %v", err)
		}
	})
	if err != nil {
		t.Fatalf("error occurred while initializing valkey: %v", err)
	}

	p := &PostgresContainer{Container: psqlC, Host: dbHost, Port: dbPort.Port()}
	v := &ValkeyContainer{Container: valkeyC, Host: valkeyHost, Port: valkeyPort.Port()}

	return &Infrastructure{
		Server:   server,
		Database: db,
		Hasher:   hasher,
		Cache:    cache,
		Postgres: p,
		Valkey:   v,
	}
}

func InitPostgres(ctx context.Context) (*testcontainers.DockerContainer, error) {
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

	return container, nil
}

func InitValkey(ctx context.Context) (*testcontainers.DockerContainer, error) {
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

	return container, nil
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
