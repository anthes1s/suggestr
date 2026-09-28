package auth_test

import (
	"context"
	"fmt"
	"log"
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

type Infrastructure struct {
	Server   *server.Server
	Database *database.Database
	Hasher   *hasher.Hasher
	Cache    *cache.Cache
	Postgres *PostgresContainer
	Valkey   *ValkeyContainer
}

type PostgresContainer struct {
	Container *testcontainers.DockerContainer
	Host      string
	Port      string
}

type ValkeyContainer struct {
	Container *testcontainers.DockerContainer
	Host      string
	Port      string
}

var psqlEnv = map[string]string{
	"POSTGRES_PASSWORD": defaultEnvironmentValue,
	"POSTGRES_USER":     defaultEnvironmentValue,
	"POSTGRES_DB":       defaultEnvironmentValue,
}

const (
	port                    = "8080"
	defaultEnvironmentValue = "testing"

	psqlImage = `postgres:18-alpine`
	psqlPort  = "5432"

	valkeyImage = "valkey/valkey:9-alpine"
	valkeyPort  = "6379"
)

func TestAuth(t *testing.T) {
	ctx := t.Context()

	infra := initInfra(ctx, t)

	router, err := auth.New(infra.Server.RootGroup, infra.Database, infra.Hasher, infra.Cache)
	if err != nil {
		t.Fatalf("error occurred while initializing auth module: %v", err)
	}

	t.Run("should create new user", func(t *testing.T) {
		argsNewUser := &auth.SignUpRequest{
			Name:     "new_testing_user",
			Email:    "new_testing_email@suggestr.com",
			Password: "new_testing_valid_pass",
		}

		res, err := router.Service.SignUp(ctx, argsNewUser)
		if err != nil {
			t.Fatalf("error occurred when calling a service: %v", err)
		}

		userFound := findUserByEmail(ctx, t, infra.Database, argsNewUser.Email)

		got := res.Email
		want := userFound.Email

		if got != want {
			t.Errorf("got %q want %q", got, want)
		}

		valid, err := infra.Hasher.Verify(userFound.Hash, argsNewUser.Password)
		if err != nil {
			t.Fatalf("error occurred when verifying hash: %v", err)
		}

		if !valid {
			t.Errorf("error occurred when verifycing hash: invalid hash")
		}
	})

	t.Run("should fail creating existing user", func(t *testing.T) {
		argsNewUser := &auth.SignUpRequest{
			Name:     "new_testing_user",
			Email:    "new_testing_email@suggestr.com",
			Password: "new_testing_valid_pass",
		}

		_, err := router.Service.SignUp(ctx, argsNewUser)

		if err == nil {
			t.Errorf("expected error but got none")
		}

		log.Println(err)
	})
}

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

func Cleanup(t testing.TB, containers ...testcontainers.Container) {
	for _, c := range containers {
		testcontainers.CleanupContainer(t, c)
	}
}
