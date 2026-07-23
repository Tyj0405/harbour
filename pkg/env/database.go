package env

import (
	"fmt"

	"github.com/kelseyhightower/envconfig"
)

type DatabaseConfig struct {
	Host     string `envconfig:"HOST"`
	Port     uint16 `envconfig:"PORT"`
	Name     string `envconfig:"NAME"`
	User     string `envconfig:"USER"`
	Password string `envconfig:"PASSWORD"`
	LogLevel string `envconfig:"LOG_LEVEL" default:"warn"`
}

func LoadDatabaseConfig() DatabaseConfig {
	var conf DatabaseConfig
	if err := envconfig.Process("DATABASE", &conf); err != nil {
		panic(fmt.Sprintf("Failed to load database config: %v", err))
	}
	return conf
}
