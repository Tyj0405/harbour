package env

import (
	"fmt"
	"strings"

	"github.com/kelseyhightower/envconfig"
)

type SmtpAuthenticationMode string

var BasicAuthenticationMode = "basic"

type SmtpConfig struct {
	Host               string                 `envconfig:"HOST"`
	Port               uint16                 `envconfig:"PORT"`
	FromName           string                 `envconfig:"FROM_NAME"`
	FromMail           string                 `envconfig:"FROM_MAIL"`
	AuthenticationMode SmtpAuthenticationMode `envconfig:"AUTHENTICATION_MODE" default:"basic"`
	Username           string                 `envconfig:"USERNAME"`
	Password           string                 `envconfig:"PASSWORD"`
	Headers            string                 `envconfig:"HEADERS"`
}

func (config *SmtpConfig) GetHeadersMap() map[string]string {
	m := make(map[string]string)
	for header := range strings.SplitSeq(config.Headers, ";") {
		parts := strings.Split(strings.TrimSpace(header), ":")
		m[strings.TrimSpace(parts[0])] = strings.TrimSpace(parts[1])
	}
	return m
}

func LoadSmtpConfig() SmtpConfig {
	var conf SmtpConfig
	if err := envconfig.Process("SMTP", &conf); err != nil {
		panic(fmt.Sprintf("Failed to load smtp config: %v", err))
	}
	return conf
}
