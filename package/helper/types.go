package helper

import (
	"github.com/testcontainers/testcontainers-go"

	"github.com/anthes1s/suggestr/internal/database"
	"github.com/anthes1s/suggestr/package/cache"
	"github.com/anthes1s/suggestr/package/hasher"
	"github.com/anthes1s/suggestr/package/qdrant"
	"github.com/anthes1s/suggestr/package/s3"
	"github.com/anthes1s/suggestr/package/server"
	"github.com/anthes1s/suggestr/package/tmdb"
)

type Infrastructure struct {
	TMDB     *tmdb.TMDB
	Qdrant   *qdrant.Qdrant
	S3Client *s3.S3
	Server   *server.Server
	Database *database.Database
	Hasher   *hasher.Hasher
	Cache    *cache.Cache
	Postgres *PostgresContainer
	Valkey   *ValkeyContainer
	Rustfs   *RustfsContainer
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

type RustfsContainer struct {
	Container *testcontainers.DockerContainer
	Host      string
	Port      string
}
