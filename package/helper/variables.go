package helper

const (
	Port                    = "8080"
	DefaultEnvironmentValue = "testing"
	PsqlImage               = `postgres:18-alpine`
	PsqlPort                = "5432"
	ValkeyImage             = "valkey/valkey:9-alpine"
	ValkeyPort              = "6379"
)

var PsqlEnv = map[string]string{
	"POSTGRES_PASSWORD": DefaultEnvironmentValue,
	"POSTGRES_USER":     DefaultEnvironmentValue,
	"POSTGRES_DB":       DefaultEnvironmentValue,
}
