package helper

const (
	Port                    = "8080"
	DefaultEnvironmentValue = "testing"
	RustfsImage             = `rustfs/rustfs:1.0.4-glibc`
	RustfsPort              = "9000"
	PsqlImage               = `postgres:18-alpine`
	PsqlPort                = "5432"
	ValkeyImage             = "valkey/valkey:9-alpine"
	ValkeyPort              = "6379"
)

var RustfsEnv = map[string]string{
	"RUSTFS_ROOT_USER":  "admin",
	"RUSTFS_ROOT_PASS":  "admin",
	"RUSTFS_ACCESS_KEY": "admin",
	"RUSTFS_SECRET_KEY": "admin",
	"RUSTFS_ADDRESS":    ":9000",
}

var PsqlEnv = map[string]string{
	"POSTGRES_PASSWORD": DefaultEnvironmentValue,
	"POSTGRES_USER":     DefaultEnvironmentValue,
	"POSTGRES_DB":       DefaultEnvironmentValue,
}
