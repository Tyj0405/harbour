package env

import (
	"fmt"

	"github.com/kelseyhightower/envconfig"
)

type RedisConfig struct {
	Host string `envconfig:"HOST"`
	Port uint16 `envconfig:"PORT"`
}

func LoadRedisConfig() RedisConfig {
	var conf RedisConfig
	if err := envconfig.Process("REDIS", &conf); err != nil {
		panic(fmt.Sprintf("Failed to load redis config: %v", err))
	}
	return conf
}
