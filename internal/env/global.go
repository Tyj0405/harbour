package env

import (
	"fmt"

	"github.com/kelseyhightower/envconfig"
)

type EnvironmentValue string

const (
	DevEnvironment  EnvironmentValue = "development"
	ProdEnvironment EnvironmentValue = "production"
)

type GlobalConfig struct {
	Timezone      string              `envconfig:"TIMEZONE" default:"Etc/Utc"`
	Environment   EnvironmentValue    `envconfig:"ENVIRONMENT" default:"prod"`
	Database      DatabaseConfig      `ignored:"true"`
	Redis         RedisConfig         `ignored:"true"`
	Jwt           JwtConfig           `ignored:"true"`
	Filestore     FilestoreConfig     `ignored:"true"`
	Smtp          SmtpConfig          `ignored:"true"`
	Observability ObservabilityConfig `ignored:"true"`
}

func LoadGlobalConfig() GlobalConfig {
	var config GlobalConfig
	if err := envconfig.Process("", &config); err != nil {
		panic(fmt.Sprintf("Failed to load general config: %v", err))
	}

	config.Database = LoadDatabaseConfig()
	config.Redis = LoadRedisConfig()
	config.Jwt = LoadJwtConfig()
	config.Filestore = LoadFilestoreConfig()
	config.Smtp = LoadSmtpConfig()
	config.Observability = LoadObservabilityConfig()
	return config
}
