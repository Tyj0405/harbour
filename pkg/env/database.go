package env

import (
	"fmt"
	"strings"

	"github.com/kelseyhightower/envconfig"
	"gorm.io/gorm/logger"
)

type DatabaseType string

const (
	DatabaseTypePostgres DatabaseType = "postgres"
)

type DatabaseConfig struct {
	Type         DatabaseType    `envconfig:"TYPE"`
	Host         string          `envconfig:"HOST"`
	Port         uint16          `envconfig:"PORT"`
	Name         string          `envconfig:"NAME"`
	User         string          `envconfig:"USER"`
	Password     string          `envconfig:"PASS"`
	LogLevel     string          `envconfig:"LOG_LEVEL" default:"warn"`
	GormLogLevel logger.LogLevel `envconfig:"-"`
}

func LoadDatabaseConfig() DatabaseConfig {
	var conf DatabaseConfig
	if err := envconfig.Process("DATABASE", &conf); err != nil {
		panic(fmt.Sprintf("Failed to load database config: %v", err))
	}
	conf.GormLogLevel = parseGormLogLevel(conf.LogLevel)
	return conf
}

func parseGormLogLevel(level string) logger.LogLevel {
	switch strings.ToLower(level) {
	case "silent":
		return logger.Silent
	case "error", "fatal":
		return logger.Error
	case "warn":
		return logger.Warn
	case "info":
		return logger.Info
	default:
		return logger.Warn
	}
}
