package env

import (
	"fmt"

	"github.com/kelseyhightower/envconfig"
)

type GlobalConfig struct {
	Timezone string `envconfig:"TIMEZONE" default:"Etc/Utc"`

	Database      DatabaseConfig      `ignored:"true"`
	Redis         RedisConfig         `ignored:"true"`
	Security      SecurityConfig      `ignored:"true"`
	Observability ObservabilityConfig `ignored:"true"`
}

func LoadGlobalConfig() GlobalConfig {
	var config GlobalConfig
	if err := envconfig.Process("", &config); err != nil {
		panic(fmt.Sprintf("Failed to load general config: %v", err))
	}

	config.Database = LoadDatabaseConfig()
	config.Redis = LoadRedisConfig()
	config.Security = LoadSecurityConfig()
	config.Observability = LoadObservabilityConfig()
	return config
}
