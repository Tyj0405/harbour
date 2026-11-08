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
	SslMode  string `envconfig:"SSL_MODE" default:"disable"`
	LogLevel string `envconfig:"LOG_LEVEL" default:"warn"`
}

func LoadDatabaseConfig() DatabaseConfig {
	var conf DatabaseConfig
	if err := envconfig.Process("DATABASE", &conf); err != nil {
		panic(fmt.Sprintf("Failed to load database config: %v", err))
	}
	return conf
}

func (c *DatabaseConfig) AsPostgresDsn() string {
	return fmt.Sprintf(
		"user=%s password=%s dbname=%s host=%s port=%d sslmode=%s",
		c.User, c.Password, c.Name, c.Host, c.Port, c.SslMode,
	)
}
