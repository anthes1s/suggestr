package auth_test

import (
	"github.com/testcontainers/testcontainers-go"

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
