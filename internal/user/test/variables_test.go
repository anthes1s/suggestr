package user_test

const (
	port                    = "8080"
	defaultEnvironmentValue = "testing"
	psqlImage               = `postgres:18-alpine`
	psqlPort                = "5432"
	valkeyImage             = "valkey/valkey:9-alpine"
	valkeyPort              = "6379"
)

var psqlEnv = map[string]string{
	"POSTGRES_PASSWORD": defaultEnvironmentValue,
	"POSTGRES_USER":     defaultEnvironmentValue,
	"POSTGRES_DB":       defaultEnvironmentValue,
}
