package auth_test

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"

	"github.com/anthes1s/suggestr/internal/auth"
	"github.com/anthes1s/suggestr/internal/cache"
	"github.com/anthes1s/suggestr/internal/database"
	"github.com/anthes1s/suggestr/internal/hasher"
	"github.com/anthes1s/suggestr/internal/server"
)

func initInfra(ctx context.Context, t testing.TB) *Infrastructure {
	t.Helper()

	server, err := initServer()
	if err != nil {
		t.Fatalf("error occurred while initializing server: %v", err)
	}

	psqlC, err := initPostgres(ctx)
	testcontainers.CleanupContainer(t, psqlC)
	if err != nil {
		t.Fatalf("error occurred while initializing postgres: %v", err)
	}

	valkeyC, err := initValkey(ctx)
	testcontainers.CleanupContainer(t, valkeyC)
	if err != nil {
		t.Fatalf("error occurred while initializing valkey: %v", err)
	}

	dbHost, err := psqlC.Host(ctx)
	if err != nil {
		t.Fatalf("error occurred when attempting to get psql hostname: %v", err)
	}

	dbPort, err := psqlC.MappedPort(ctx, psqlPort)
	if err != nil {
		t.Fatalf("error occurred when attempting to get psql mapped port: %v", err)
	}

	valkeyHost, err := valkeyC.Host(ctx)
	if err != nil {
		t.Fatalf("error occurred when attempting to get valkey hostname: %v", err)
	}

	valkeyPort, err := valkeyC.MappedPort(ctx, valkeyPort)
	if err != nil {
		t.Fatalf("error occurred when attempting to get valkey mapped port: %v", err)
	}

	db, err := database.New(ctx, &database.Config{
		URL: fmt.Sprintf(
			"postgres://%s:%s@%s:%s/%s?sslmode=disable",
			psqlEnv["POSTGRES_USER"],
			psqlEnv["POSTGRES_PASSWORD"],
			dbHost,
			dbPort.Port(),
			psqlEnv["POSTGRES_DB"],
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

func initPostgres(ctx context.Context) (*testcontainers.DockerContainer, error) {
	container, err := testcontainers.Run(
		ctx, psqlImage,
		testcontainers.WithExposedPorts(psqlPort),
		testcontainers.WithEnv(psqlEnv),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").WithOccurrence(2).WithStartupTimeout(30*time.Second),
		),
	)
	if err != nil {
		return nil, err
	}

	return container, nil
}

func initValkey(ctx context.Context) (*testcontainers.DockerContainer, error) {
	container, err := testcontainers.Run(
		ctx, valkeyImage,
		testcontainers.WithExposedPorts(valkeyPort),
		testcontainers.WithWaitStrategy(
			wait.ForLog("Ready to accept connections").WithStartupTimeout(30*time.Second),
		),
	)
	if err != nil {
		return nil, err
	}

	return container, nil
}

func initServer() (*server.Server, error) {
	config := &server.ServerConfig{
		Port: port,
		CORS: nil,
	}

	server, err := server.New(config)
	if err != nil {
		return nil, err
	}

	return server, nil
}

func findUserByEmail(ctx context.Context, t testing.TB, db *database.Database, email string) *auth.User {
	t.Helper()
	var user auth.User

	query := `
		SELECT created_at, updated_at, id, name, email, hash FROM users WHERE email = $1
	`

	if err := db.Pool.QueryRow(ctx, query, email).Scan(&user.CreatedAt, &user.UpdatedAt, &user.ID, &user.Name, &user.Email, &user.Hash); err != nil {
		t.Errorf("error occurred during scanning into a variable: %v", err)
	}

	return &user
}

func findSession(ctx context.Context, t testing.TB, c *cache.Cache, sid string) *cache.SessionMetadata {
	t.Helper()

	cmd := c.Client.Get(ctx, sid)

	b, err := cmd.Bytes()
	if err != nil {
		t.Fatalf("error occurred while extracting bytes from valkey cmd: %v", err)
	}

	var meta cache.SessionMetadata
	if err := json.Unmarshal(b, &meta); err != nil {
		t.Fatalf("error occurred while unmarshaling json: %v", err)
	}

	return &meta
}
