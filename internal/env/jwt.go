package env

import (
	"fmt"

	"github.com/kelseyhightower/envconfig"
)

type EncryptConfig struct {
	EncryptKey    string `envconfig:"ENCRYPT_KEY"`
	ExpireSeconds int    `envconfig:"EXPIRE_SECONDS" default:"900"`
}

type JwtConfig struct {
	Access  EncryptConfig `ignored:"true"`
	Refresh EncryptConfig `ignored:"true"`
}

func LoadJwtConfig() JwtConfig {
	var accessConf EncryptConfig
	if err := envconfig.Process("JWT_ACCESS", &accessConf); err != nil {
		panic(fmt.Sprintf("Failed to load jwt access config: %v", err))
	}
	var refreshConf EncryptConfig
	if err := envconfig.Process("JWT_REFRESH", &refreshConf); err != nil {
		panic(fmt.Sprintf("Failed to load jwt refresh config: %v", err))
	}
	var conf JwtConfig
	if err := envconfig.Process("JWT", &conf); err != nil {
		panic(fmt.Sprintf("Failed to load jwt config: %v", err))
	}

	conf.Access = accessConf
	conf.Refresh = refreshConf
	return conf
}
