package env

import (
	"fmt"

	"github.com/kelseyhightower/envconfig"
)

type SecurityConfig struct {
	EncryptKey     string `envconfig:"ENCRYPT_KEY" default:""`
	EncryptEnabled bool   `envconfig:"ENCRYPT_ENABLED" default:"true"`
	Timeout        uint   `envconfig:"TIMEOUT" default:"15"`
}

func LoadSecurityConfig() SecurityConfig {
	var conf SecurityConfig
	if err := envconfig.Process("SECURITY", &conf); err != nil {
		panic(fmt.Sprintf("Failed to load security config: %v", err))
	}
	return conf
}
